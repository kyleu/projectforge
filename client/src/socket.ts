let appUnloading = false;
let unloadHandlerAttached = false;
const maxPendingMessages = 100;

export interface SocketMessage {
  readonly channel: string;
  readonly cmd: string;
  readonly param: unknown;
}

export type Message = SocketMessage;

function sanitizeLogText(value: string) {
  return value.replaceAll("\r", "").replaceAll("\n", "");
}

function socketLogMessage(msg: SocketMessage) {
  return {
    channel: sanitizeLogText(msg.channel),
    cmd: sanitizeLogText(msg.cmd)
  };
}

function socketUrl(u?: string) {
  u ??= "/connect";
  if (u.startsWith("ws")) {
    return u;
  }
  const l = document.location;
  let protocol = "ws";
  if (l.protocol === "https:") {
    protocol = "wss";
  }
  if (!u.startsWith("/")) {
    u = "/" + u;
  }
  return protocol + `://${l.host}${u}`;
}

export class Socket {
  readonly debug: boolean;
  private readonly open: (s: Socket) => void;
  private readonly recv: (m: SocketMessage) => void;
  private readonly err: (svc: string, err: string) => void;
  readonly id: string;
  readonly url?: string;
  connected: boolean;
  pauseSeconds: number;
  pendingMessages: SocketMessage[];
  connectTime?: number;
  closed?: boolean;
  sock?: WebSocket;
  private retryTimer?: ReturnType<typeof setTimeout>;
  private openedAt?: number;
  private connectTimer?: ReturnType<typeof setTimeout>;

  constructor(
    debug: boolean,
    o: (s: Socket) => void,
    r: (m: SocketMessage) => void,
    e: (svc: string, err: string) => void,
    url?: string,
    id?: string,
    private readonly retry?: (seconds: number) => void
  ) {
    this.debug = debug;
    this.open = o;
    this.recv = r;
    this.err = e;
    this.id = id ?? "anonymous";
    this.url = socketUrl(url);
    this.connected = false;
    this.pauseSeconds = 1;
    this.pendingMessages = [];

    this.connect();
  }

  connect() {
    if (!unloadHandlerAttached) {
      window.addEventListener("beforeunload", () => {
        appUnloading = true;
      });
      unloadHandlerAttached = true;
    }
    if (this.closed || appUnloading) return;
    clearTimeout(this.retryTimer);
    this.connectTime = Date.now();
    this.openedAt = undefined;
    this.sock = new WebSocket(socketUrl(this.url));
    this.connectTimer = setTimeout(() => this.sock?.close(), 10000);
    this.sock.onopen = () => {
      clearTimeout(this.connectTimer);
      this.connected = true;
      this.openedAt = Date.now();
      this.pendingMessages.forEach((msg) => {
        this.send(msg);
      });
      this.pendingMessages = [];
      if (this.debug) {
        console.log("WebSocket connected");
      }
      this.open(this);
    };
    this.sock.onmessage = (event) => {
      let msg: SocketMessage;
      try {
        msg = JSON.parse(String(event.data)) as SocketMessage;
      } catch (err) {
        this.err("socket", `invalid message payload: ${String(err)}`);
        return;
      }
      if (this.debug) {
        console.debug("[socket]: receive", socketLogMessage(msg));
      }
      if (msg.cmd === "close-connection") {
        this.disconnect();
      } else {
        this.recv(msg);
      }
    };
    this.sock.onerror = (event) => {
      this.err("socket", event.type);
    };
    this.sock.onclose = () => {
      clearTimeout(this.connectTimer);
      this.connected = false;
      if (appUnloading || this.closed) return;
      // A brief successful handshake must not reset backoff during an outage.
      if (this.openedAt !== undefined && Date.now() - this.openedAt >= 10000) this.pauseSeconds = 1;
      this.pauseSeconds = Math.min(this.pauseSeconds * 2, 30);
      this.retry?.(this.pauseSeconds);
      this.retryTimer = setTimeout(() => this.connect(), this.pauseSeconds * 1000);
    };
  }

  reconnect(force = false) {
    if (this.closed || (this.connected && !force)) return;
    this.connected = false;
    clearTimeout(this.connectTimer);
    clearTimeout(this.retryTimer);
    if (this.sock) {
      this.sock.onclose = null;
      this.sock.onerror = null;
      this.sock.onopen = null;
      this.sock.onmessage = null;
      this.sock.close();
    }
    this.connect();
  }

  disconnect() {
    this.closed = true;
    this.connected = false;
    clearTimeout(this.connectTimer);
    clearTimeout(this.retryTimer);
    this.pendingMessages = [];
    this.sock?.close();
  }

  send(msg: SocketMessage) {
    if (this.debug) {
      console.debug("out", socketLogMessage(msg));
    }
    if (!this.sock) {
      throw new Error("socket not initialized");
    }
    if (this.connected) {
      const m = JSON.stringify(msg, null, 2);
      this.sock.send(m);
    } else {
      this.pendingMessages.push(msg);
      if (this.pendingMessages.length > maxPendingMessages) {
        this.pendingMessages.shift();
      }
    }
  }
}

export function socketInit() {
  return Socket;
}
