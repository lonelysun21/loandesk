package catalog

import (
	"testing"
	"testing/synctest"
)

var snapshot = []Book{
	{42, "a", 0}, {7, "b", 30}, {0, "c", 0},
	{18, "d", 5}, {23, "e", 0}, {51, "f", 0},
}

func countCases() map[string][]Book {
	return map[string][]Book{
		"empty":            {},
		"all available":    {{1, "a", 0}, {2, "b", 0}, {3, "c", 0}},
		"all on loan":      {{1, "a", 5}, {2, "b", 10}},
		"only id zero":     {{0, "zero", 0}},
		"lecture snapshot": snapshot,
	}
}

func TestCounts(t *testing.T) {
	for name, books := range countCases() {
		for _, workers := range []int{1, 2, 8} {
			t.Run(name, func(t *testing.T) {
				report := Collect(Run(books, workers, nil))
				if err := report.Verify(books); err != nil {
					t.Fatalf("Verify failed for %s/%d workers: %v", name, workers, err)
				}
				seq := Sequential(books)
				mtx := WithMutex(books, workers)
				if report.Available != seq || mtx != seq {
					t.Errorf("%s/%d workers: channel=%d mutex=%d sequential=%d",
						name, workers, report.Available, mtx, seq)
				}
			})
		}
	}
}

func TestVerify_MissingID(t *testing.T) {
	books := []Book{{1, "a", 0}, {2, "b", 0}}
	report := Report{Records: 1, Available: 1, Seen: map[int]int{1: 1}}
	if err := report.Verify(books); err == nil {
		t.Fatal("expected error for missing ID")
	}
}

func TestVerify_DuplicateID(t *testing.T) {
	books := []Book{{1, "a", 0}}
	report := Report{Records: 2, Available: 2, Seen: map[int]int{1: 2}}
	if err := report.Verify(books); err == nil {
		t.Fatal("expected error for duplicate ID in report")
	}
}

func TestRun_PanicsOnZeroWorkers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	Run(snapshot, 0, nil)
}

func TestWithMutex_PanicsOnZeroWorkers(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	WithMutex(snapshot, 0)
}

func TestRun_Cancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		done := make(chan struct{})
		results := Run(snapshot, 2, done)
		synctest.Wait()
		close(done)
		synctest.Wait()
		if _, ok := <-results; ok {
			t.Fatal("expected results to be closed after cancellation")
		}
	})
}

func TestRun_CancelAfterOneResult(t *testing.T) {
	done := make(chan struct{})
	results := Run(snapshot, 2, done)
	<-results
	close(done)
	for range results {
	}
}
