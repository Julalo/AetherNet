import { WebSocketServer } from "ws";
import { SignalingServer } from "./signaling";

const PORT = parseInt(process.env.SIGNALING_PORT ?? "3001", 10);

const wss = new WebSocketServer({ port: PORT });
const server = new SignalingServer(wss);

wss.on("listening", () => {
  console.log(`[AetherNet] Signaling server listening on ws://0.0.0.0:${PORT}`);
  console.log(`[AetherNet] Waiting for peers to connect...`);
});

process.on("SIGINT", () => {
  console.log("\n[AetherNet] Shutting down signaling server...");
  wss.close(() => process.exit(0));
});

setInterval(() => {
  console.log(`[AetherNet] Active peers: ${server.peerCount}`);
}, 10_000);
