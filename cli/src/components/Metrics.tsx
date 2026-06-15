import React from "react";
import { Box, Text } from "ink";

export interface SwarmMetrics {
  totalGFLOPS: number;
  completedTasks: number;
  failedTasks: number;
  uptimeSeconds: number;
}

interface Props {
  metrics: SwarmMetrics;
}

const formatUptime = (s: number): string => {
  const h = Math.floor(s / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(sec).padStart(2, "0")}`;
};

export const Metrics: React.FC<Props> = ({ metrics }) => (
  <Box flexDirection="column" gap={1}>
    <Text bold color="cyan">{"  SWARM METRICS"}</Text>
    <Box gap={4} marginTop={1}>
      <Box flexDirection="column">
        <Text dimColor>Global GFLOPS</Text>
        <Text color="magenta" bold>{metrics.totalGFLOPS.toFixed(2)}</Text>
      </Box>
      <Box flexDirection="column">
        <Text dimColor>Completed</Text>
        <Text color="green" bold>{metrics.completedTasks}</Text>
      </Box>
      <Box flexDirection="column">
        <Text dimColor>Failed</Text>
        <Text color="red" bold>{metrics.failedTasks}</Text>
      </Box>
      <Box flexDirection="column">
        <Text dimColor>Uptime</Text>
        <Text color="yellow" bold>{formatUptime(metrics.uptimeSeconds)}</Text>
      </Box>
    </Box>
  </Box>
);
