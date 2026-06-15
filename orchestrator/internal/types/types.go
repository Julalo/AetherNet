package types

import "time"

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusAssigned   TaskStatus = "assigned"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

type Priority int

const (
	PriorityLow    Priority = 0
	PriorityNormal Priority = 5
	PriorityHigh   Priority = 10
)

// Job is a large unit of work submitted by a client.
type Job struct {
	ID          string            `json:"id"`
	WasmBytes   []byte            `json:"wasm_bytes"`
	InputData   []byte            `json:"input_data"`
	ChunkSize   int               `json:"chunk_size"`
	Priority    Priority          `json:"priority"`
	SubmittedAt time.Time         `json:"submitted_at"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// MicroTask is a single unit produced by splitting a Job.
type MicroTask struct {
	ID        string     `json:"id"`
	JobID     string     `json:"job_id"`
	Sequence  int        `json:"sequence"`
	WasmBytes []byte     `json:"wasm_bytes"`
	Input     []byte     `json:"input"`
	Priority  Priority   `json:"priority"`
	Status    TaskStatus `json:"status"`
	Attempts  int        `json:"attempts"`
	CreatedAt time.Time  `json:"created_at"`
	AssignedTo string   `json:"assigned_to,omitempty"`
}

// TaskResult holds the output from one node for one MicroTask.
type TaskResult struct {
	TaskID       string        `json:"task_id"`
	NodeID       string        `json:"node_id"`
	Output       []byte        `json:"output"`
	OutputHash   string        `json:"output_hash"`
	ExecutionMs  int64         `json:"execution_ms"`
	FuelConsumed uint64        `json:"fuel_consumed"`
	Success      bool          `json:"success"`
	Error        string        `json:"error,omitempty"`
	ReceivedAt   time.Time     `json:"received_at"`
}

// VerifiedResult is the consensus-approved result for a MicroTask.
type VerifiedResult struct {
	TaskID    string `json:"task_id"`
	JobID     string `json:"job_id"`
	Sequence  int    `json:"sequence"`
	Output    []byte `json:"output"`
	Agreement int    `json:"agreement"` // number of nodes that agreed
}

// NodeInfo tracks a worker node in the swarm.
type NodeInfo struct {
	ID           string    `json:"id"`
	Addr         string    `json:"addr"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	ActiveTasks  int       `json:"active_tasks"`
	FLOPS        float64   `json:"flops"`
}
