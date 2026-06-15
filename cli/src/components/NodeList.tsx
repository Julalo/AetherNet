import React from "react";
import { Box, Text } from "ink";

export interface NodeData {
  id: string;
  addr: string;
  activeTasks: number;
  flops: number;
  lastSeen: string;
}

interface Props {
  nodes: NodeData[];
}

export const NodeList: React.FC<Props> = ({ nodes }) => (
  <Box flexDirection="column">
    <Text bold color="cyan">
      {"  ACTIVE NODES "}
      <Text dimColor>({nodes.length})</Text>
    </Text>
    <Box marginTop={1} flexDirection="column">
      {nodes.length === 0 ? (
        <Text dimColor>  No nodes connected.</Text>
      ) : (
        nodes.map((n) => (
          <Box key={n.id} gap={2}>
            <Text color="green">●</Text>
            <Text>{n.id.slice(0, 8)}</Text>
            <Text dimColor>{n.addr}</Text>
            <Text>tasks: <Text color="yellow">{n.activeTasks}</Text></Text>
            <Text>GFLOPS: <Text color="magenta">{(n.flops / 1e9).toFixed(1)}</Text></Text>
          </Box>
        ))
      )}
    </Box>
  </Box>
);
