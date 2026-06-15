export type SignalMessageType =
  | "register"
  | "peer-list"
  | "offer"
  | "answer"
  | "ice-candidate"
  | "peer-disconnected"
  | "error";

export interface SignalMessage {
  type: SignalMessageType;
  peerId?: string;
  targetId?: string;
  payload?: unknown;
}

export interface PeerInfo {
  peerId: string,
  connectedAt: number;
  lastSeen: number;
  role: "provider" | "consumer" | "both";
}
