package node

import (
	"sync"
	"time"

	"github.com/julalo/aethernet/orchestrator/internal/types"
)

const heartbeatTTL = 30 * time.Second

// Registry tracks all active worker nodes in the swarm.
type Registry struct {
	mu    sync.RWMutex
	nodes map[string]*types.NodeInfo
}

func NewRegistry() *Registry {
	r := &Registry{nodes: make(map[string]*types.NodeInfo)}
	go r.sweepLoop()
	return r
}

func (r *Registry) Register(node *types.NodeInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	node.LastHeartbeat = time.Now()
	r.nodes[node.ID] = node
}

func (r *Registry) Heartbeat(nodeID string, flops float64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[nodeID]
	if !ok {
		return false
	}
	n.LastHeartbeat = time.Now()
	n.FLOPS = flops
	return true
}

func (r *Registry) Deregister(nodeID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.nodes, nodeID)
}

// PickN returns up to n nodes with the fewest active tasks.
func (r *Registry) PickN(n int) []*types.NodeInfo {
	r.mu.RLock()
	all := make([]*types.NodeInfo, 0, len(r.nodes))
	for _, nd := range r.nodes {
		all = append(all, nd)
	}
	r.mu.RUnlock()

	// Simple selection: sort-free, just walk and pick least-loaded.
	picked := make([]*types.NodeInfo, 0, n)
	for len(picked) < n && len(all) > 0 {
		best := 0
		for i := 1; i < len(all); i++ {
			if all[i].ActiveTasks < all[best].ActiveTasks {
				best = i
			}
		}
		picked = append(picked, all[best])
		all = append(all[:best], all[best+1:]...)
	}
	return picked
}

func (r *Registry) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.nodes)
}

func (r *Registry) All() []*types.NodeInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*types.NodeInfo, 0, len(r.nodes))
	for _, n := range r.nodes {
		out = append(out, n)
	}
	return out
}

func (r *Registry) sweepLoop() {
	ticker := time.NewTicker(heartbeatTTL / 2)
	defer ticker.Stop()
	for range ticker.C {
		r.sweepStale()
	}
}

func (r *Registry) sweepStale() {
	r.mu.Lock()
	defer r.mu.Unlock()
	cutoff := time.Now().Add(-heartbeatTTL)
	for id, n := range r.nodes {
		if n.LastHeartbeat.Before(cutoff) {
			delete(r.nodes, id)
		}
	}
}
