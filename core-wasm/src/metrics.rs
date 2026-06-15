use std::time::{Duration, Instant};

pub struct ExecutionTimer {
    start: Instant,
}

impl ExecutionTimer {
    pub fn start() -> Self {
        Self {
            start: Instant::now(),
        }
    }

    pub fn elapsed_us(&self) -> u64 {
        let elapsed: Duration = self.start.elapsed();
        elapsed.as_micros() as u64
    }
}
