import React, { useEffect, useState } from "react";
import { Box, Text, useInput, useApp } from "ink";
import { NodeList, NodeData } from "./components/NodeList";
import { TaskQueue, TaskEntry } from "./components/TaskQueue";
import { Metrics, SwarmMetrics } from "./components/Metrics";

const ORCHESTRATOR = process.env.ORCHESTRATOR_URL ?? "http://localhost:4000";

interface StatusResponse {
  nodes: number;
  queue_depth: number;
}

export const App: React.FC = () => {
  const { exit } = useApp();
  const [nodes, setNodes] = useState<NodeData[]>([]);
  const [tasks, setTasks] = useState<TaskEntry[]>([]);
  const [queueDepth, setQueueDepth] = useState(0);
  const [metrics, setMetrics] = useState<SwarmMetrics>({
    totalGFLOPS: 0,
    completedTasks: 0,
    failedTasks: 0,
    uptimeSeconds: 0,
  });
  const [error, setError] = useState<string | null>(null);
  const [tick, setTick] = useState(0);

  useInput((input: string) => {
    if (input === "q") exit();
  });

  // Uptime counter
  useEffect(() => {
    const id = setInterval(() => {
      setMetrics((m) => ({ ...m, uptimeSeconds: m.uptimeSeconds + 1 }));
      setTick((t) => t + 1);
    }, 1000);
    return () => clearInterval(id);
  }, []);

  // Poll orchestrator for status
  useEffect(() => {
    if (tick % 2 !== 0) return;
    fetch(`${ORCHESTRATOR}/status`)
      .then((r) => r.json() as Promise<StatusResponse>)
      .then((data) => {
        setQueueDepth(data.queue_depth);
        setError(null);
      })
      .catch((e: unknown) => {
        setError(`Cannot reach orchestrator at ${ORCHESTRATOR}: ${e}`);
      });
  }, [tick]);

  const divider = "─".repeat(60);

  return (
    <Box flexDirection="column" padding={1} gap={1}>
      {/* Header */}
      <Box>
        <Text bold color="cyan">
          {"  ⬡ AetherNet "}<Text dimColor>v0.1.0</Text>
          {"  "}
          <Text dimColor>Press </Text>
          <Text bold>q</Text>
          <Text dimColor> to quit</Text>
        </Text>
      </Box>

      <Text dimColor>{divider}</Text>

      {error ? (
        <Text color="red">{"  ⚠ "}{error}</Text>
      ) : null}

      <Metrics metrics={metrics} />
      <Text dimColor>{divider}</Text>
      <NodeList nodes={nodes} />
      <Text dimColor>{divider}</Text>
      <TaskQueue tasks={tasks} queueDepth={queueDepth} />
    </Box>
  );
};
