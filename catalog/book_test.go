package catalog

import (
	"strings"
	"testing"
)

func TestLoadCSV_Valid(t *testing.T) {
	data := "id,title,loan_days\n42,Test Book,0\n7,Other Book,30\n"
	books, err := LoadCSV(strings.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 2 {
		t.Fatalf("got %d books, want 2", len(books))
	}
	if books[0].ID != 42 || books[0].Title != "Test Book" || books[0].LoanDays != 0 {
		t.Errorf("unexpected book 0: %+v", books[0])
	}
}

func TestLoadCSV_BadHeader(t *testing.T) {
	if _, err := LoadCSV(strings.NewReader("a,b,c\n1,x,0\n")); err == nil {
		t.Fatal("expected error for bad header")
	}
}

func TestLoadCSV_InvalidID(t *testing.T) {
	if _, err := LoadCSV(strings.NewReader("id,title,loan_days\nabc,Title,0\n")); err == nil {
		t.Fatal("expected error for invalid id")
	}
}

func TestLoadCSV_EmptyTitle(t *testing.T) {
	if _, err := LoadCSV(strings.NewReader("id,title,loan_days\n1,,0\n")); err == nil {
		t.Fatal("expected error for empty title")
	}
}

func TestLoadCSV_NegativeLoanDays(t *testing.T) {
	if _, err := LoadCSV(strings.NewReader("id,title,loan_days\n1,Title,-5\n")); err == nil {
		t.Fatal("expected error for negative loan_days")
	}
}

func TestLoadCSV_WrongFieldCount(t *testing.T) {
	if _, err := LoadCSV(strings.NewReader("id,title,loan_days\n1,Title\n")); err == nil {
		t.Fatal("expected error for wrong field count")
	}
}

func TestLoadCSV_DuplicateID(t *testing.T) {
	_, err := LoadCSV(strings.NewReader("id,title,loan_days\n7,A,0\n1,B,0\n7,C,0\n"))
	if err == nil {
		t.Fatal("expected error for duplicate id")
	}
	if !strings.Contains(err.Error(), "line 4: duplicate id 7 (first seen on line 2)") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestLoadCSV_ZeroIDValid(t *testing.T) {
	books, err := LoadCSV(strings.NewReader("id,title,loan_days\n0,Title,0\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(books) != 1 || books[0].ID != 0 {
		t.Errorf("unexpected books: %+v", books)
	}
}

func TestSequential(t *testing.T) {
	books := []Book{{1, "a", 0}, {2, "b", 5}, {3, "c", 0}}
	if got := Sequential(books); got != 2 {
		t.Errorf("Sequential = %d, want 2", got)
	}
}
