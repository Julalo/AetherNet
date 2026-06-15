use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct WorkloadRequest {
    pub task_id: Option<String>,
    pub wasm_bytes: Vec<u8>,
    pub input: serde_json::Value,
    pub timeout_ms: u64,
    pub memory_limit_bytes: u64,
    pub fuel_limit: Option<u64>,
}

impl WorkloadRequest {
    pub fn fuel_budget(&self) -> u64 {
        self.fuel_limit
            .unwrap_or_else(|| self.timeout_ms.saturating_mul(1_000_000))
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "PascalCase")]
pub enum ExecutionStatus {
    Success,
    Timeout,
    MemoryExceeded,
    Trap,
    InvalidModule,
    FuelExhausted,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TaskMetrics {
    pub execution_time_us: u64,
    pub fuel_consumed: u64,
    pub peak_memory_pages: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ExecutionResult {
    pub task_id: String,
    pub status: ExecutionStatus,
    pub output: Option<serde_json::Value>,
    pub error: Option<String>,
    pub metrics: TaskMetrics,
}
