import React from "react";
import { Box, Text } from "ink";

export interface TaskEntry {
  id: string;
  jobId: string;
  status: "pending" | "assigned" | "completed" | "failed";
  attempts: number;
}

interface Props {
  tasks: TaskEntry[];
  queueDepth: number;
}

const statusColor = (s: TaskEntry["status"]) => {
  switch (s) {
    case "pending":   return "yellow";
    case "assigned":  return "blue";
    case "completed": return "green";
    case "failed":    return "red";
  }
};

export const TaskQueue: React.FC<Props> = ({ tasks, queueDepth }) => (
  <Box flexDirection="column">
    <Text bold color="cyan">
      {"  TASK QUEUE "}
      <Text dimColor>(depth: {queueDepth})</Text>
    </Text>
    <Box marginTop={1} flexDirection="column">
      {tasks.length === 0 ? (
        <Text dimColor>  Queue is empty.</Text>
      ) : (
        tasks.slice(0, 8).map((t) => (
          <Box key={t.id} gap={2}>
            <Text color={statusColor(t.status)}>[{t.status.toUpperCase().padEnd(9)}]</Text>
            <Text>{t.id.slice(0, 16)}</Text>
            <Text dimColor>job:{t.jobId.slice(0, 8)}</Text>
            {t.attempts > 0 && <Text color="red">retry:{t.attempts}</Text>}
          </Box>
        ))
      )}
      {tasks.length > 8 && (
        <Text dimColor>  … and {tasks.length - 8} more</Text>
      )}
    </Box>
  </Box>
);
