package catalog

import (
	"errors"
	"sync"
)

var (
	ErrNotFound    = errors.New("book not found")
	ErrOnLoan      = errors.New("book is already on loan")
	ErrNotBorrowed = errors.New("book is not on loan to this member")
)

const EarlierLoan = "(earlier loan)"

type Registry struct {
	mu    sync.Mutex
	books map[int]Book
	loans map[int]string
}

func NewRegistry(books []Book) *Registry {
	r := &Registry{
		books: make(map[int]Book, len(books)),
		loans: make(map[int]string),
	}
	for _, b := range books {
		r.books[b.ID] = b
		if b.LoanDays > 0 {
			r.loans[b.ID] = EarlierLoan
		}
	}
	return r
}

func (r *Registry) Borrow(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	if _, onLoan := r.loans[id]; onLoan {
		return ErrOnLoan
	}
	r.loans[id] = member
	return nil
}

func (r *Registry) Return(id int, member string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[id]; !ok {
		return ErrNotFound
	}
	holder, onLoan := r.loans[id]
	if !onLoan || holder != member {
		return ErrNotBorrowed
	}
	delete(r.loans, id)
	return nil
}

func (r *Registry) Holder(id int) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	holder, ok := r.loans[id]
	return holder, ok
}

func (r *Registry) Available() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for id := range r.books {
		if _, onLoan := r.loans[id]; !onLoan {
			count++
		}
	}
	return count
}

func (r *Registry) Total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.books)
}
