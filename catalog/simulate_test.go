package catalog

import (
	"fmt"
	"testing"
)

func TestSimulate(t *testing.T) {
	books := []Book{
		{1, "a", 0}, {2, "b", 0}, {3, "c", 0}, {4, "d", 0},
		{5, "e", 0}, {6, "f", 0}, {7, "g", 0},
		{8, "h", 5}, {9, "i", 5}, {10, "j", 5}, {11, "k", 5}, {12, "l", 5},
	}
	ids := make([]int, len(books))
	for i, b := range books {
		ids[i] = b.ID
	}

	for _, members := range []int{1, 3, 8} {
		names := make([]string, members)
		for i := range names {
			names[i] = fmt.Sprintf("member%d", i)
		}

		reg := NewRegistry(books)
		outcomes := Simulate(reg, names, ids)
		summary := Summarize(outcomes)
		if summary.Borrowed != 7 {
			t.Errorf("members=%d: Borrowed = %d, want 7", members, summary.Borrowed)
		}

		holders := make(map[int]string)
		for _, o := range outcomes {
			if o.Err == nil {
				if prev, ok := holders[o.BookID]; ok {
					t.Errorf("book %d lent twice: %s and %s", o.BookID, prev, o.Member)
				}
				holders[o.BookID] = o.Member
				h, _ := reg.Holder(o.BookID)
				if h != o.Member {
					t.Errorf("registry holder for book %d is %q, want %q", o.BookID, h, o.Member)
				}
			}
		}
	}
}
