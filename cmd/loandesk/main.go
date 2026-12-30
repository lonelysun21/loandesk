package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/lonelysun21/loandesk/catalog"
)

func main() {
	file := flag.String("file", "books.csv", "path to the catalog CSV file")
	workers := flag.Int("workers", 4, "number of counting workers")
	members := flag.Int("members", 3, "number of simulated borrowing members")
	flag.Parse()

	if err := run(os.Stdout, *file, *workers, *members); err != nil {
		fmt.Fprintf(os.Stderr, "loandesk: %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, path string, workers, members int) error {
	if workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", workers)
	}
	if members < 1 {
		return fmt.Errorf("-members must be at least 1, got %d", members)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()

	books, err := catalog.LoadCSV(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	fmt.Fprintf(w, "Loaded %d books from %s\n", len(books), path)

	report := catalog.Collect(catalog.Run(books, workers, nil))
	fmt.Fprintf(w, "Records %d\n", report.Records)

	sequential := catalog.Sequential(books)
	fmt.Fprintf(w, "Sequential %d\n", sequential)
	fmt.Fprintf(w, "Channel %d\n", report.Available)

	mutexCount := catalog.WithMutex(books, workers)
	fmt.Fprintf(w, "Mutex %d\n", mutexCount)

	if err := report.Verify(books); err != nil {
		return err
	}
	if sequential != report.Available || sequential != mutexCount {
		return fmt.Errorf("counts disagree: sequential %d, channel %d, mutex %d",
			sequential, report.Available, mutexCount)
	}
	fmt.Fprintf(w, "Every ID seen once: true\n")

	done := make(chan struct{})
	cancelled := catalog.Run(books, workers, done)
	<-cancelled
	close(done)
	for range cancelled {
	}
	fmt.Fprintf(w, "Cancelled run stopped\n")

	memberNames := make([]string, members)
	for i := range memberNames {
		memberNames[i] = fmt.Sprintf("member%d", i+1)
	}
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}

	reg := catalog.NewRegistry(books)
	fmt.Fprintf(w, "Members %d tried %d books each\n", members, len(books))

	outcomes := catalog.Simulate(reg, memberNames, ids)
	summary := catalog.Summarize(outcomes)
	fmt.Fprintf(w, "Borrowed %d, rejected %d\n", summary.Borrowed, summary.Rejected)
	fmt.Fprintf(w, "Available after simulation %d\n", reg.Available())

	for _, o := range outcomes {
		if o.Err == nil {
			if err := reg.Return(o.BookID, o.Member); err != nil {
				return fmt.Errorf("returning book %d: %w", o.BookID, err)
			}
		}
	}
	fmt.Fprintf(w, "Available after returns %d\n", reg.Available())

	return nil
}
