use anyhow::Context;
use wasmtime::{AsContext, Config, Engine, Instance, Linker, Memory, Module, Store, TypedFunc};

use crate::{
    metrics::ExecutionTimer,
    sandbox::AetherResourceLimiter,
    types::{ExecutionResult, ExecutionStatus, TaskMetrics, WorkloadRequest},
};

pub struct WasmExecutor {
    engine: Engine,
}

struct StoreState {
    limiter: AetherResourceLimiter,
}

impl WasmExecutor {
    pub fn new() -> anyhow::Result<Self> {
        let mut config = Config::new();
        config.consume_fuel(true);
        config.cranelift_opt_level(wasmtime::OptLevel::Speed);
        let engine = Engine::new(&config)?;
        Ok(Self { engine })
    }

    pub fn execute(&self, request: &WorkloadRequest) -> ExecutionResult {
        let task_id = request
            .task_id
            .clone()
            .unwrap_or_else(|| uuid::Uuid::new_v4().to_string());

        let timer = ExecutionTimer::start();

        match self.run_sandboxed(request, &task_id) {
            Ok(result) => result,
            Err(e) => ExecutionResult {
                task_id,
                status: ExecutionStatus::Trap,
                output: None,
                error: Some(format!("{e:#}")),
                metrics: TaskMetrics {
                    execution_time_us: timer.elapsed_us(),
                    fuel_consumed: 0,
                    peak_memory_pages: 0,
                },
            },
        }
    }

    fn run_sandboxed(
        &self,
        request: &WorkloadRequest,
        task_id: &str,
    ) -> anyhow::Result<ExecutionResult> {
        let module = Module::from_binary(&self.engine, &request.wasm_bytes)
            .map_err(|e| anyhow::anyhow!("InvalidModule: {e}"))?;

        let limiter = AetherResourceLimiter::new(request.memory_limit_bytes);
        let state = StoreState { limiter };

        let mut store = Store::new(&self.engine, state);
        store.limiter(|s| &mut s.limiter);
        store
            .set_fuel(request.fuel_budget())
            .context("Failed to set fuel budget")?;

        let mut linker: Linker<StoreState> = Linker::new(&self.engine);
        Self::register_host_functions(&mut linker)?;

        let timer = ExecutionTimer::start();

        let instance = linker
            .instantiate(&mut store, &module)
            .map_err(|e| anyhow::anyhow!("Instantiation failed: {e}"))?;

        let invoke_result = self.invoke_workload(&mut store, &instance, &module, request);

        let execution_time_us = timer.elapsed_us();
        let fuel_remaining = store.get_fuel().unwrap_or(0);
        let fuel_consumed = request.fuel_budget().saturating_sub(fuel_remaining);
        let peak_memory_pages = store.data().limiter.peak_memory_pages;

        let metrics = TaskMetrics {
            execution_time_us,
            fuel_consumed,
            peak_memory_pages,
        };

        match invoke_result {
            Ok(output) => Ok(ExecutionResult {
                task_id: task_id.to_string(),
                status: ExecutionStatus::Success,
                output: Some(output),
                error: None,
                metrics,
            }),
            Err(e) => {
                let err_str = format!("{e:#}");
                let status = classify_error(&err_str);
                Ok(ExecutionResult {
                    task_id: task_id.to_string(),
                    status,
                    output: None,
                    error: Some(err_str),
                    metrics,
                })
            }
        }
    }

    fn invoke_workload(
        &self,
        store: &mut Store<StoreState>,
        instance: &Instance,
        module: &Module,
        request: &WorkloadRequest,
    ) -> anyhow::Result<serde_json::Value> {
        // Prefer full AetherNet ABI: aethernet_run(input_ptr: i32, input_len: i32) -> i64
        if let Ok(func) = instance
            .get_typed_func::<(i32, i32), i64>(&mut *store, "aethernet_run")
        {
            let memory = instance
                .get_memory(&mut *store, "memory")
                .context("Module must export 'memory'")?;
            return self.invoke_aethernet_abi(store, instance, memory, func, request);
        }

        // Fallback: simple compute(a: i64, b: i64) -> i64 for testing
        if let Ok(func) = instance
            .get_typed_func::<(i64, i64), i64>(&mut *store, "compute")
        {
            let a = request.input.get("a").and_then(|v| v.as_i64()).unwrap_or(0);
            let b = request.input.get("b").and_then(|v| v.as_i64()).unwrap_or(0);
            let result = func.call(&mut *store, (a, b))?;
            return Ok(serde_json::json!({ "result": result }));
        }

        let exports: Vec<String> = module.exports().map(|e| e.name().to_string()).collect();
        anyhow::bail!(
            "No recognised entry point. Module exports: {:?}. \
             Expected 'aethernet_run(i32,i32)->i64' or 'compute(i64,i64)->i64'.",
            exports
        )
    }

    fn invoke_aethernet_abi(
        &self,
        store: &mut Store<StoreState>,
        instance: &Instance,
        memory: Memory,
        func: TypedFunc<(i32, i32), i64>,
        request: &WorkloadRequest,
    ) -> anyhow::Result<serde_json::Value> {
        let input_bytes = serde_json::to_vec(&request.input)?;
        let input_len = input_bytes.len() as i32;

        // Try module-exported allocator first; fall back to end-of-first-page bump.
        let alloc_ptr: i32 = if let Ok(alloc_fn) =
            instance.get_typed_func::<i32, i32>(&mut *store, "alloc")
        {
            alloc_fn.call(&mut *store, input_len)?
        } else {
            let size = memory.data_size(store.as_context());
            // Place input near the end of existing memory, 8-byte aligned.
            let offset = (size.saturating_sub(input_bytes.len())) & !7;
            offset as i32
        };

        memory.write(&mut *store, alloc_ptr as usize, &input_bytes)?;

        let packed = func.call(&mut *store, (alloc_ptr, input_len))?;

        // upper 32 bits = output pointer, lower 32 bits = output length
        let out_ptr = ((packed >> 32) & 0xFFFF_FFFF) as usize;
        let out_len = (packed & 0xFFFF_FFFF) as usize;

        if out_len == 0 {
            return Ok(serde_json::Value::Null);
        }

        let mut out_bytes = vec![0u8; out_len];
        memory.read(store.as_context(), out_ptr, &mut out_bytes)?;

        let output: serde_json::Value = serde_json::from_slice(&out_bytes).unwrap_or_else(|_| {
            serde_json::Value::String(String::from_utf8_lossy(&out_bytes).into_owned())
        });

        Ok(output)
    }

    fn register_host_functions(linker: &mut Linker<StoreState>) -> anyhow::Result<()> {
        linker.func_wrap("env", "aethernet_log", |_msg_ptr: i32, _msg_len: i32| {})?;
        Ok(())
    }
}

fn classify_error(err: &str) -> ExecutionStatus {
    let lower = err.to_lowercase();
    if lower.contains("out of fuel") || lower.contains("fuel") {
        ExecutionStatus::FuelExhausted
    } else if lower.contains("out of memory")
        || (lower.contains("memory") && lower.contains("limit"))
    {
        ExecutionStatus::MemoryExceeded
    } else if lower.contains("invalidmodule") || lower.contains("failed to parse") {
        ExecutionStatus::InvalidModule
    } else {
        ExecutionStatus::Trap
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::types::WorkloadRequest;

    fn make_compute_wasm() -> Vec<u8> {
        let wat = r#"
            (module
              (func (export "compute") (param i64 i64) (result i64)
                local.get 0
                local.get 1
                i64.add
              )
              (memory (export "memory") 1)
            )
        "#;
        wat::parse_str(wat).expect("WAT parse failed")
    }

    fn make_request(wasm_bytes: Vec<u8>, input: serde_json::Value) -> WorkloadRequest {
        WorkloadRequest {
            task_id: Some("test-task-1".to_string()),
            wasm_bytes,
            input,
            timeout_ms: 1000,
            memory_limit_bytes: 64 * 1024 * 1024,
            fuel_limit: Some(10_000_000),
        }
    }

    #[test]
    fn test_compute_addition() {
        let executor = WasmExecutor::new().unwrap();
        let wasm = make_compute_wasm();
        let req = make_request(wasm, serde_json::json!({ "a": 7, "b": 13 }));
        let result = executor.execute(&req);
        assert_eq!(result.status, ExecutionStatus::Success);
        let output = result.output.unwrap();
        assert_eq!(output["result"], 20);
        assert!(result.metrics.execution_time_us > 0);
        assert!(result.metrics.fuel_consumed > 0);
    }

    #[test]
    fn test_invalid_module() {
        let executor = WasmExecutor::new().unwrap();
        let req = make_request(vec![0xDE, 0xAD, 0xBE, 0xEF], serde_json::json!({}));
        let result = executor.execute(&req);
        assert!(matches!(
            result.status,
            ExecutionStatus::Trap | ExecutionStatus::InvalidModule
        ));
        assert!(result.error.is_some());
    }

    #[test]
    fn test_fuel_exhaustion() {
        let wat = r#"
            (module
              (func (export "compute") (param i64 i64) (result i64)
                (loop $inf
                  br $inf
                )
                i64.const 0
              )
              (memory (export "memory") 1)
            )
        "#;
        let wasm = wat::parse_str(wat).unwrap();
        let executor = WasmExecutor::new().unwrap();
        let mut req = make_request(wasm, serde_json::json!({ "a": 1, "b": 2 }));
        req.fuel_limit = Some(500);
        let result = executor.execute(&req);
        assert!(matches!(
            result.status,
            ExecutionStatus::FuelExhausted | ExecutionStatus::Trap
        ));
    }

    #[test]
    fn test_metrics_populated() {
        let executor = WasmExecutor::new().unwrap();
        let wasm = make_compute_wasm();
        let req = make_request(wasm, serde_json::json!({ "a": 100, "b": 200 }));
        let result = executor.execute(&req);
        assert_eq!(result.status, ExecutionStatus::Success);
        assert!(result.metrics.fuel_consumed > 0);
        assert!(result.metrics.execution_time_us > 0);
    }
}
