package catalog

import "sync"

type Outcome struct {
	Member string
	BookID int
	Err    error
}

func Simulate(reg *Registry, members []string, ids []int) []Outcome {
	outcomes := make(chan Outcome)

	var wg sync.WaitGroup
	for k, member := range members {
		wg.Go(func() {
			n := len(ids)
			for i := 0; i < n; i++ {
				id := ids[(k+i)%n]
				err := reg.Borrow(id, member)
				outcomes <- Outcome{Member: member, BookID: id, Err: err}
			}
		})
	}

	go func() {
		wg.Wait()
		close(outcomes)
	}()

	var result []Outcome
	for o := range outcomes {
		result = append(result, o)
	}
	return result
}

type Summary struct {
	Borrowed  int
	Rejected  int
	PerMember map[string]int
}

func Summarize(outcomes []Outcome) Summary {
	s := Summary{PerMember: make(map[string]int)}
	for _, o := range outcomes {
		if o.Err == nil {
			s.Borrowed++
			s.PerMember[o.Member]++
		} else {
			s.Rejected++
		}
	}
	return s
}
