package consensus

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"

	"github.com/julalo/aethernet/orchestrator/internal/types"
)

const requiredReplicas = 3
const quorum = 2

// Engine collects results from multiple nodes and produces a verified output
// when a quorum of identical results is reached.
type Engine struct {
	mu      sync.Mutex
	pending map[string][]*types.TaskResult // task_id → results
	onVerified func(*types.VerifiedResult)
}

func NewEngine(onVerified func(*types.VerifiedResult)) *Engine {
	return &Engine{
		pending:    make(map[string][]*types.TaskResult),
		onVerified: onVerified,
	}
}

// Submit records a result from one node. When quorum is reached the
// onVerified callback is called with the agreed output.
func (e *Engine) Submit(result *types.TaskResult) error {
	result.OutputHash = hashOutput(result.Output)

	e.mu.Lock()
	defer e.mu.Unlock()

	results := append(e.pending[result.TaskID], result)
	e.pending[result.TaskID] = results

	if len(results) < quorum {
		return nil
	}

	verified, ok := e.tryReachConsensus(result.TaskID, results)
	if !ok {
		if len(results) >= requiredReplicas {
			delete(e.pending, result.TaskID)
			return fmt.Errorf("consensus failed for task %s: no quorum among %d results", result.TaskID, len(results))
		}
		return nil
	}

	delete(e.pending, result.TaskID)
	if e.onVerified != nil {
		go e.onVerified(verified)
	}
	return nil
}

func (e *Engine) tryReachConsensus(taskID string, results []*types.TaskResult) (*types.VerifiedResult, bool) {
	counts := make(map[string]int)
	byHash := make(map[string]*types.TaskResult)
	for _, r := range results {
		counts[r.OutputHash]++
		byHash[r.OutputHash] = r
	}
	for hash, count := range counts {
		if count >= quorum {
			r := byHash[hash]
			return &types.VerifiedResult{
				TaskID:    taskID,
				JobID:     r.TaskID, // will be set properly by dispatcher
				Output:    r.Output,
				Agreement: count,
			}, true
		}
	}
	return nil, false
}

// RequiredReplicas returns the number of nodes each task must be sent to.
func RequiredReplicas() int { return requiredReplicas }

func hashOutput(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
