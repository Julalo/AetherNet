use clap::Parser;
use core_wasm::{ExecutionResult, WasmExecutor, WorkloadRequest};
use std::path::PathBuf;

#[derive(Parser, Debug)]
#[command(name = "aethernet-executor", about = "AetherNet sandboxed WASM executor")]
struct Args {
    #[arg(long, help = "Path to .wasm file")]
    wasm: PathBuf,

    #[arg(long, default_value = "{}", help = "JSON input for the workload")]
    input: String,

    #[arg(long, default_value_t = 500, help = "Execution timeout in milliseconds")]
    timeout_ms: u64,

    #[arg(long, default_value_t = 64, help = "Memory limit in MiB")]
    memory_mb: u64,

    #[arg(long, help = "Optional task ID (UUID generated if omitted)")]
    task_id: Option<String>,

    #[arg(long, help = "Fuel limit (overrides timeout-based default)")]
    fuel_limit: Option<u64>,
}

fn main() -> anyhow::Result<()> {
    let args = Args::parse();

    let wasm_bytes = std::fs::read(&args.wasm)
        .map_err(|e| anyhow::anyhow!("Failed to read {:?}: {}", args.wasm, e))?;

    let input: serde_json::Value = serde_json::from_str(&args.input)
        .map_err(|e| anyhow::anyhow!("Invalid JSON input: {}", e))?;

    let request = WorkloadRequest {
        task_id: args.task_id,
        wasm_bytes,
        input,
        timeout_ms: args.timeout_ms,
        memory_limit_bytes: args.memory_mb * 1024 * 1024,
        fuel_limit: args.fuel_limit,
    };

    let executor = WasmExecutor::new()?;
    let result: ExecutionResult = executor.execute(&request);

    println!("{}", serde_json::to_string_pretty(&result)?);

    if result.status == core_wasm::ExecutionStatus::Success {
        std::process::exit(0);
    } else {
        std::process::exit(1);
    }
}
