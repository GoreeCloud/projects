// Package preview provides an isolated synthetic project model.
package preview

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"
)

type Issue struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Project  string `json:"project"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
	Revision int    `json:"revision"`
}

var statuses = []string{"Backlog", "Planned", "In progress", "In review", "Completed"}
var ErrConflict = errors.New("issue revision conflict")
var ErrMissing = errors.New("issue not found")
var ErrInvalid = errors.New("invalid issue fields")

type Store struct {
	mu     sync.RWMutex
	issues []Issue
	next   int
}

func New() *Store {
	return &Store{next: 4, issues: []Issue{
		{"DEMO-1", "Sketch project navigation", "sandbox", "In progress", "High", 1},
		{"DEMO-2", "Review milestone dependencies", "sandbox", "Planned", "Medium", 1},
		{"DEMO-3", "Write a test checklist", "sandbox", "Completed", "Low", 1},
	}}
}
func (s *Store) List() []Issue {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Issue{}, s.issues...)
}
func Statuses() []string { return append([]string{}, statuses...) }

func (s *Store) Create(title, priority string) (Issue, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > 160 || !contains([]string{"None", "Low", "Medium", "High", "Urgent"}, priority) {
		return Issue{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.issues) >= 250 {
		return Issue{}, errors.New("synthetic preview limit reached")
	}
	i := Issue{fmt.Sprintf("DEMO-%d", s.next), title, "sandbox", "Backlog", priority, 1}
	s.next++
	s.issues = append(s.issues, i)
	return i, nil
}
func contains(list []string, item string) bool {
	for _, v := range list {
		if item == v {
			return true
		}
	}
	return false
}
func (s *Store) Transition(id, status string, revision int) (Issue, error) {
	if !contains(statuses, status) || revision < 1 {
		return Issue{}, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for n := range s.issues {
		i := &s.issues[n]
		if i.ID != id {
			continue
		}
		if i.Revision != revision {
			return Issue{}, ErrConflict
		}
		i.Status = status
		i.Revision++
		return *i, nil
	}
	return Issue{}, ErrMissing
}
