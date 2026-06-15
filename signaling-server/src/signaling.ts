import WebSocket from "ws";
import { v4 as uuidv4 } from "uuid";
import { PeerInfo, SignalMessage } from "./types";

const PEER_TTL_MS = 30_000;

export class SignalingServer {
  private peers = new Map<string, { ws: WebSocket; info: PeerInfo }>();

  constructor(private readonly wss: WebSocket.Server) {
    this.wss.on("connection", (ws) => this.onConnection(ws));
    setInterval(() => this.sweepStalePeers(), PEER_TTL_MS);
  }

  private onConnection(ws: WebSocket): void {
    const tempId = `pending-${uuidv4()}`;
    let peerId: string = tempId;

    ws.on("message", (data) => {
      try {
        const msg: SignalMessage = JSON.parse(data.toString());
        this.handleMessage(ws, peerId, msg, (id) => { peerId = id; });
      } catch {
        this.send(ws, { type: "error", payload: { message: "Invalid JSON" } });
      }
    });

    ws.on("close", () => this.onDisconnect(peerId));
    ws.on("error", () => this.onDisconnect(peerId));
  }

  private handleMessage(
    ws: WebSocket,
    currentId: string,
    msg: SignalMessage,
    updateId: (id: string) => void
  ): void {
    switch (msg.type) {
      case "register": {
        const peerId = uuidv4();
        const role = (msg.payload as { role?: string })?.role;
        const info: PeerInfo = {
          peerId,
          connectedAt: Date.now(),
          lastSeen: Date.now(),
          role: role === "provider" || role === "consumer" ? role : "both",
        };
        this.peers.set(peerId, { ws, info });
        updateId(peerId);
        this.send(ws, { type: "register", peerId, payload: { peerId } });

        // Broadcast updated peer list to everyone.
        this.broadcastPeerList();
        break;
      }

      case "offer":
      case "answer":
      case "ice-candidate": {
        const target = msg.targetId && this.peers.get(msg.targetId);
        if (!target) {
          this.send(ws, { type: "error", payload: { message: "Target peer not found" } });
          return;
        }
        this.send(target.ws, { ...msg, peerId: currentId });
        this.touchPeer(currentId);
        break;
      }

      case "peer-list": {
        this.send(ws, {
          type: "peer-list",
          payload: this.activePeerList(),
        });
        break;
      }

      default:
        this.send(ws, { type: "error", payload: { message: `Unknown message type: ${msg.type}` } });
    }
  }

  private onDisconnect(peerId: string): void {
    if (!this.peers.has(peerId)) return;
    this.peers.delete(peerId);
    // Notify remaining peers.
    this.broadcast({ type: "peer-disconnected", peerId });
    this.broadcastPeerList();
  }

  private touchPeer(peerId: string): void {
    const entry = this.peers.get(peerId);
    if (entry) entry.info.lastSeen = Date.now();
  }

  private sweepStalePeers(): void {
    const now = Date.now();
    for (const [id, { info }] of this.peers) {
      if (now - info.lastSeen > PEER_TTL_MS) {
        this.onDisconnect(id);
      }
    }
  }

  private activePeerList(): PeerInfo[] {
    return Array.from(this.peers.values()).map((e) => e.info);
  }

  private broadcastPeerList(): void {
    this.broadcast({ type: "peer-list", payload: this.activePeerList() });
  }

  private broadcast(msg: SignalMessage): void {
    for (const { ws } of this.peers.values()) {
      this.send(ws, msg);
    }
  }

  private send(ws: WebSocket, msg: SignalMessage): void {
    if (ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(msg));
    }
  }

  get peerCount(): number {
    return this.peers.size;
  }
}
