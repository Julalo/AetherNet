package queue

import (
	"container/heap"
	"sync"

	"github.com/julalo/aethernet/orchestrator/internal/types"
)

type item struct {
	task     *types.MicroTask
	priority int
	index    int
}

type minHeap []*item

func (h minHeap) Len() int            { return len(h) }
func (h minHeap) Less(i, j int) bool  { return h[i].priority > h[j].priority } // max-heap by priority
func (h minHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i]; h[i].index = i; h[j].index = j }
func (h *minHeap) Push(x interface{}) { it := x.(*item); it.index = len(*h); *h = append(*h, it) }
func (h *minHeap) Pop() interface{}   { old := *h; n := len(old); it := old[n-1]; old[n-1] = nil; *h = old[:n-1]; return it }

// PriorityQueue is a thread-safe priority queue of MicroTasks.
type PriorityQueue struct {
	mu   sync.Mutex
	heap minHeap
	cond *sync.Cond
}

func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{}
	pq.cond = sync.NewCond(&pq.mu)
	heap.Init(&pq.heap)
	return pq
}

func (pq *PriorityQueue) Push(task *types.MicroTask) {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	heap.Push(&pq.heap, &item{task: task, priority: int(task.Priority)})
	pq.cond.Signal()
}

// Pop blocks until a task is available or the queue is closed.
func (pq *PriorityQueue) Pop() *types.MicroTask {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	for pq.heap.Len() == 0 {
		pq.cond.Wait()
	}
	it := heap.Pop(&pq.heap).(*item)
	return it.task
}

// TryPop returns a task immediately or nil if the queue is empty.
func (pq *PriorityQueue) TryPop() *types.MicroTask {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if pq.heap.Len() == 0 {
		return nil
	}
	return heap.Pop(&pq.heap).(*item).task
}

func (pq *PriorityQueue) Len() int {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	return pq.heap.Len()
}

// Broadcast wakes all blocked Pop() callers (used for shutdown).
func (pq *PriorityQueue) Broadcast() {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	pq.cond.Broadcast()
}
