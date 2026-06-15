package dispatcher

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/julalo/aethernet/orchestrator/internal/consensus"
	"github.com/julalo/aethernet/orchestrator/internal/node"
	"github.com/julalo/aethernet/orchestrator/internal/queue"
	"github.com/julalo/aethernet/orchestrator/internal/types"
)

const (
	maxAttempts      = 5
	assignmentTimeoutMs = 5000
)

// SendFunc is the transport-agnostic callback that sends a MicroTask to a node.
type SendFunc func(nodeID string, task *types.MicroTask) error

// Dispatcher splits jobs, enqueues micro-tasks, and assigns them to nodes.
type Dispatcher struct {
	queue    *queue.PriorityQueue
	registry *node.Registry
	engine   *consensus.Engine
	send     SendFunc

	mu       sync.Mutex
	inflight map[string]*inflightTask // task_id → inflight
}

type inflightTask struct {
	task      *types.MicroTask
	assignedAt time.Time
}

func NewDispatcher(
	pq *queue.PriorityQueue,
	reg *node.Registry,
	eng *consensus.Engine,
	send SendFunc,
) *Dispatcher {
	d := &Dispatcher{
		queue:    pq,
		registry: reg,
		engine:   eng,
		send:     send,
		inflight: make(map[string]*inflightTask),
	}
	go d.timeoutLoop()
	return d
}

// Submit splits a Job into MicroTasks and enqueues them.
func (d *Dispatcher) Submit(job *types.Job) ([]string, error) {
	if len(job.InputData) == 0 {
		return nil, fmt.Errorf("job %s has empty input data", job.ID)
	}
	chunkSize := job.ChunkSize
	if chunkSize <= 0 {
		chunkSize = 256
	}

	var taskIDs []string
	for i, seq := 0, 0; i < len(job.InputData); i, seq = i+chunkSize, seq+1 {
		end := i + chunkSize
		if end > len(job.InputData) {
			end = len(job.InputData)
		}
		input, _ := json.Marshal(map[string]interface{}{
			"chunk":    job.InputData[i:end],
			"sequence": seq,
		})
		task := &types.MicroTask{
			ID:        fmt.Sprintf("%s-%d", job.ID, seq),
			JobID:     job.ID,
			Sequence:  seq,
			WasmBytes: job.WasmBytes,
			Input:     input,
			Priority:  job.Priority,
			Status:    types.TaskStatusPending,
			CreatedAt: time.Now(),
		}
		d.queue.Push(task)
		taskIDs = append(taskIDs, task.ID)
	}
	return taskIDs, nil
}

// Dispatch pops tasks from the queue and sends each to requiredReplicas nodes.
// This runs in its own goroutine.
func (d *Dispatcher) Dispatch() {
	for {
		task := d.queue.Pop()
		if task == nil {
			return
		}
		nodes := d.registry.PickN(consensus.RequiredReplicas())
		if len(nodes) == 0 {
			// Re-queue and back off briefly when no nodes are available.
			time.Sleep(500 * time.Millisecond)
			d.queue.Push(task)
			continue
		}
		for _, n := range nodes {
			clone := *task
			clone.AssignedTo = n.ID
			clone.Status = types.TaskStatusAssigned
			d.trackInflight(&clone)
			if err := d.send(n.ID, &clone); err != nil {
				d.untrackInflight(clone.ID)
				d.queue.Push(task) // re-enqueue on send failure
			}
		}
	}
}

// ReceiveResult feeds a node's result into the consensus engine.
func (d *Dispatcher) ReceiveResult(result *types.TaskResult) error {
	d.untrackInflight(result.TaskID)
	return d.engine.Submit(result)
}

func (d *Dispatcher) trackInflight(task *types.MicroTask) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.inflight[task.ID] = &inflightTask{task: task, assignedAt: time.Now()}
}

func (d *Dispatcher) untrackInflight(taskID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.inflight, taskID)
}

func (d *Dispatcher) timeoutLoop() {
	ticker := time.NewTicker(time.Duration(assignmentTimeoutMs) * time.Millisecond)
	defer ticker.Stop()
	for range ticker.C {
		d.requeStale()
	}
}

func (d *Dispatcher) requeStale() {
	deadline := time.Now().Add(-time.Duration(assignmentTimeoutMs) * time.Millisecond)
	d.mu.Lock()
	var stale []*types.MicroTask
	for id, it := range d.inflight {
		if it.assignedAt.Before(deadline) {
			it.task.Attempts++
			if it.task.Attempts < maxAttempts {
				stale = append(stale, it.task)
			}
			delete(d.inflight, id)
		}
	}
	d.mu.Unlock()

	for _, t := range stale {
		t.Status = types.TaskStatusPending
		t.AssignedTo = ""
		d.queue.Push(t)
	}
}
