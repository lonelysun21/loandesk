package catalog

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func testBooks() []Book {
	return []Book{
		{1, "Available Book", 0},
		{2, "On Loan Book", 10},
	}
}

func TestRegistry_BorrowReturn(t *testing.T) {
	reg := NewRegistry(testBooks())
	if err := reg.Borrow(1, "alice"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if holder, ok := reg.Holder(1); !ok || holder != "alice" {
		t.Errorf("Holder = %q, %v; want alice, true", holder, ok)
	}
	if err := reg.Return(1, "alice"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegistry_BorrowNotFound(t *testing.T) {
	reg := NewRegistry(testBooks())
	if err := reg.Borrow(999, "alice"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestRegistry_BorrowOnLoan(t *testing.T) {
	reg := NewRegistry(testBooks())
	if err := reg.Borrow(2, "alice"); !errors.Is(err, ErrOnLoan) {
		t.Errorf("err = %v, want ErrOnLoan (starts on loan)", err)
	}
	if holder, _ := reg.Holder(2); holder != EarlierLoan {
		t.Errorf("Holder = %q, want %q", holder, EarlierLoan)
	}
}

func TestRegistry_ReturnNotBorrowed(t *testing.T) {
	reg := NewRegistry(testBooks())
	if err := reg.Return(1, "alice"); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("err = %v, want ErrNotBorrowed", err)
	}
}

func TestRegistry_ReturnWrongMember(t *testing.T) {
	reg := NewRegistry(testBooks())
	reg.Borrow(1, "alice")
	if err := reg.Return(1, "bob"); !errors.Is(err, ErrNotBorrowed) {
		t.Errorf("err = %v, want ErrNotBorrowed", err)
	}
}

func TestRegistry_ConcurrentBorrowSameBook(t *testing.T) {
	reg := NewRegistry([]Book{{1, "Popular Book", 0}})
	var wg sync.WaitGroup
	successes := make(chan bool, 100)
	for i := range 100 {
		member := fmt.Sprintf("member%d", i)
		wg.Go(func() {
			successes <- reg.Borrow(1, member) == nil
		})
	}
	wg.Wait()
	close(successes)

	count := 0
	for ok := range successes {
		if ok {
			count++
		}
	}
	if count != 1 {
		t.Errorf("successful borrows = %d, want 1", count)
	}
}
