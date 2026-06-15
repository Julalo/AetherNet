use wasmtime::ResourceLimiter;

pub struct AetherResourceLimiter {
    pub memory_limit_bytes: u64,
    pub peak_memory_pages: u32,
}

impl AetherResourceLimiter {
    pub fn new(memory_limit_bytes: u64) -> Self {
        Self {
            memory_limit_bytes,
            peak_memory_pages: 0,
        }
    }
}

impl ResourceLimiter for AetherResourceLimiter {
    fn memory_growing(
        &mut self,
        current: usize,
        desired: usize,
        maximum: Option<usize>,
    ) -> anyhow::Result<bool> {
        let desired_bytes = desired as u64;
        if desired_bytes > self.memory_limit_bytes {
            return Ok(false);
        }
        if let Some(max) = maximum {
            if desired > max {
                return Ok(false);
            }
        }
        // Track peak in pages (1 page = 64 KiB).
        let desired_pages = (desired / 65536) as u32;
        if desired_pages > self.peak_memory_pages {
            self.peak_memory_pages = desired_pages;
        }
        let _ = current;
        Ok(true)
    }

    fn table_growing(
        &mut self,
        current: usize,
        desired: usize,
        maximum: Option<usize>,
    ) -> anyhow::Result<bool> {
        let _ = current;
        if let Some(max) = maximum {
            return Ok(desired <= max);
        }
        Ok(true)
    }
}
