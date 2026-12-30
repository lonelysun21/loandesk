package catalog

import (
	"fmt"
	"sync"
)

type Result struct {
	ID        int
	Available bool
}

func Run(books []Book, workers int, done <-chan struct{}) <-chan Result {
	if workers < 1 {
		panic("catalog: workers must be at least 1")
	}

	jobs := make(chan Book)
	results := make(chan Result)

	go feed(books, jobs, done)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			worker(jobs, results, done)
		})
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	return results
}

func feed(books []Book, jobs chan<- Book, done <-chan struct{}) {
	defer close(jobs)
	for _, b := range books {
		select {
		case jobs <- b:
		case <-done:
			return
		}
	}
}

func worker(jobs <-chan Book, results chan<- Result, done <-chan struct{}) {
	for b := range jobs {
		r := Result{ID: b.ID, Available: b.Available()}
		select {
		case results <- r:
		case <-done:
			return
		}
	}
}

type Report struct {
	Records   int
	Available int
	Seen      map[int]int
}

func Collect(results <-chan Result) Report {
	report := Report{Seen: make(map[int]int)}
	for r := range results {
		report.Records++
		if r.Available {
			report.Available++
		}
		report.Seen[r.ID]++
	}
	return report
}

func (r Report) Verify(books []Book) error {
	if len(r.Seen) != len(books) {
		return fmt.Errorf("catalog: expected %d distinct IDs, saw %d", len(books), len(r.Seen))
	}
	wantAvailable := 0
	for _, b := range books {
		count, ok := r.Seen[b.ID]
		if !ok {
			return fmt.Errorf("catalog: missing result for book %d", b.ID)
		}
		if count != 1 {
			return fmt.Errorf("catalog: book %d seen %d times, want 1", b.ID, count)
		}
		if b.Available() {
			wantAvailable++
		}
	}
	if r.Available != wantAvailable {
		return fmt.Errorf("catalog: available count %d, want %d", r.Available, wantAvailable)
	}
	return nil
}

func WithMutex(books []Book, workers int) int {
	if workers < 1 {
		panic("catalog: workers must be at least 1")
	}

	var mu sync.Mutex
	count := 0

	var wg sync.WaitGroup
	for k := range workers {
		wg.Go(func() {
			for i := k; i < len(books); i += workers {
				if books[i].Available() {
					mu.Lock()
					count++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	return count
}
