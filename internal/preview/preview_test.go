package preview

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestSyntheticFixture(t *testing.T) {
	s := New()
	l := s.List()
	if len(l) != 3 || l[0].ID != "DEMO-1" {
		t.Fatal(l)
	}
	l[0].Title = "Changed copy"
	if s.List()[0].Title == "Changed copy" {
		t.Fatal("store leaked")
	}
}
func TestCreate(t *testing.T) {
	s := New()
	i, e := s.Create("  Review test  ", "High")
	if e != nil || i.ID != "DEMO-4" || i.Title != "Review test" || i.Status != "Backlog" || i.Revision != 1 {
		t.Fatal(i, e)
	}
	for _, v := range []string{"", strings.Repeat("a", 161)} {
		if _, e := s.Create(v, "High"); !errors.Is(e, ErrInvalid) {
			t.Fatal(e)
		}
	}
	if _, e := s.Create("Test", "bad"); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
func TestTransition(t *testing.T) {
	s := New()
	i, e := s.Transition("DEMO-1", "Completed", 1)
	if e != nil || i.Revision != 2 || i.Status != "Completed" {
		t.Fatal(i, e)
	}
	if _, e := s.Transition("DEMO-1", "Planned", 1); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e := s.Transition("none", "Planned", 1); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	if _, e := s.Transition("DEMO-1", "unknown", 2); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
func TestConcurrentRevision(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := s.Transition("DEMO-1", "Completed", 1); results <- e }()
	}
	wg.Wait()
	close(results)
	ok, conflict := 0, 0
	for e := range results {
		if e == nil {
			ok++
		} else if errors.Is(e, ErrConflict) {
			conflict++
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatal(ok, conflict)
	}
}
