package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/julalo/aethernet/orchestrator/internal/consensus"
	"github.com/julalo/aethernet/orchestrator/internal/dispatcher"
	"github.com/julalo/aethernet/orchestrator/internal/node"
	"github.com/julalo/aethernet/orchestrator/internal/queue"
	"github.com/julalo/aethernet/orchestrator/internal/types"
)

func main() {
	port := os.Getenv("ORCHESTRATOR_PORT")
	if port == "" {
		port = "4000"
	}

	registry := node.NewRegistry()
	pq := queue.NewPriorityQueue()

	eng := consensus.NewEngine(func(result *types.VerifiedResult) {
		log.Printf("[consensus] task %s verified (agreement=%d)", result.TaskID, result.Agreement)
	})

	sendFn := func(nodeID string, task *types.MicroTask) error {
		log.Printf("[dispatch] sending task %s to node %s", task.ID, nodeID)
		return nil
	}

	disp := dispatcher.NewDispatcher(pq, registry, eng, sendFn)
	go disp.Dispatch()

	mux := http.NewServeMux()

	// POST /jobs — submit a new job
	mux.HandleFunc("/jobs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var job types.Job
		if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		job.SubmittedAt = time.Now()
		taskIDs, err := disp.Submit(&job)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]interface{}{
			"job_id":   job.ID,
			"tasks":    len(taskIDs),
			"task_ids": taskIDs,
		})
	})

	// POST /results — node submits a task result
	mux.HandleFunc("/results", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var result types.TaskResult
		if err := json.NewDecoder(r.Body).Decode(&result); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		result.ReceivedAt = time.Now()
		if err := disp.ReceiveResult(&result); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "accepted"})
	})

	// POST /nodes/register — node registers itself
	mux.HandleFunc("/nodes/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var info types.NodeInfo
		if err := json.NewDecoder(r.Body).Decode(&info); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		registry.Register(&info)
		writeJSON(w, http.StatusOK, map[string]string{"status": "registered", "node_id": info.ID})
	})

	// POST /nodes/heartbeat — node sends a heartbeat
	mux.HandleFunc("/nodes/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			NodeID string  `json:"node_id"`
			FLOPS  float64 `json:"flops"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		if !registry.Heartbeat(body.NodeID, body.FLOPS) {
			http.Error(w, "node not registered", http.StatusNotFound)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// GET /status — swarm overview
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"nodes":       registry.Count(),
			"queue_depth": pq.Len(),
		})
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("[AetherNet] Orchestrator listening on http://0.0.0.0%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("orchestrator: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
