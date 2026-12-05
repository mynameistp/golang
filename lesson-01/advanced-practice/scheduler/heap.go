package scheduler

import "time"

type entry struct {
	task  *Task
	next  time.Time
	index int
}

type taskHeap []*entry

// Len implements [heap.Interface].
func (t taskHeap) Len() int {
	return len(t)
}

// Less implements [heap.Interface].
func (h taskHeap) Less(i int, j int) bool {
	return h[i].next.Before(h[j].next)
}

// Pop implements [heap.Interface].
func (t *taskHeap) Pop() any {
	old := *t
	n := len(old)
	e := old[n-1]
	old[n-1] = nil
	e.index = -1
	*t = old[:n-1]
	return e
}

// Push implements [heap.Interface].
func (t *taskHeap) Push(x any) {
	e := x.(*entry)
	e.index = len(*t)
	*t = append(*t, e)
}

// Swap implements [heap.Interface].
func (t taskHeap) Swap(i int, j int) {
	t[i], t[j] = t[j], t[i]
	t[i].index = i
	t[j].index = j
}

func (t taskHeap) len() int {
	return len(t)
}

func nextOccurrence(prev time.Time, interval time.Duration, now time.Time) time.Time {
	next := prev.Add(interval)
	for !next.After(now) {
		next = next.Add(interval)
	}
	return next
}
