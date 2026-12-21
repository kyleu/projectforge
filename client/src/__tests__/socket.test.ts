/* @vitest-environment happy-dom */
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Socket } from "../socket";

class MockWebSocket {
  static instances: MockWebSocket[] = [];
  url: string;
  sent: string[] = [];
  closeCalled = false;
  onopen?: () => void;
  onmessage?: (event: { data: string }) => void;
  onerror?: (event: { type: string }) => void;
  onclose?: () => void;

  constructor(url: string) {
    this.url = url;
    MockWebSocket.instances.push(this);
  }

  send(data: string) {
    this.sent.push(data);
  }

  close() {
    this.closeCalled = true;
    this.onclose?.();
  }

  triggerOpen() {
    this.onopen?.();
  }

  triggerMessage(data: unknown) {
    this.onmessage?.({ data: JSON.stringify(data) });
  }

  triggerRawMessage(data: string) {
    this.onmessage?.({ data });
  }

  triggerError(type = "error") {
    this.onerror?.({ type });
  }

  triggerClose() {
    this.onclose?.();
  }
}

beforeEach(() => {
  MockWebSocket.instances = [];
  globalThis.WebSocket = MockWebSocket as unknown as typeof WebSocket;
});

afterEach(() => {
  vi.useRealTimers();
  vi.clearAllTimers();
  document.body.innerHTML = "";
});

describe("socket", () => {
  it("queues messages until connected", () => {
    const sock = new Socket(
      false,
      () => undefined,
      () => undefined,
      () => undefined,
      "ws://example"
    );
    const ws = MockWebSocket.instances[0];
    expect(ws.url).toBe("ws://example");

    sock.send({ channel: "c", cmd: "ping", param: { ok: true } });
    expect(sock.pendingMessages).toHaveLength(1);
    expect(ws.sent).toHaveLength(0);

    ws.triggerOpen();
    expect(sock.pendingMessages).toHaveLength(0);
    expect(ws.sent).toHaveLength(1);

    const payload = JSON.parse(ws.sent[0] ?? "{}") as {
      cmd?: string;
      param?: { ok?: boolean };
    };
    expect(payload.cmd).toBe("ping");
    expect(payload.param?.ok).toBe(true);
  });

  it("handles close-connection and disconnects", () => {
    vi.useFakeTimers();
    const sock = new Socket(
      false,
      () => undefined,
      () => undefined,
      () => undefined,
      "ws://example"
    );
    const ws = MockWebSocket.instances[0];
    ws.triggerOpen();

    ws.triggerMessage({ channel: "c", cmd: "close-connection", param: {} });
    expect(sock.closed).toBe(true);

    expect(sock.connected).toBe(false);
    expect(ws.closeCalled).toBe(true);
    vi.advanceTimersByTime(60000);
    expect(MockWebSocket.instances).toHaveLength(1);
  });

  it("reports invalid message payloads", () => {
    const err = vi.fn();
    const sock = new Socket(
      false,
      () => undefined,
      () => undefined,
      err,
      "ws://example"
    );
    const ws = MockWebSocket.instances[0];
    ws.triggerOpen();

    ws.triggerRawMessage("not-json");
    expect(err).toHaveBeenCalledTimes(1);
    expect(err.mock.calls[0]?.[0]).toBe("socket");
    expect(String(err.mock.calls[0]?.[1])).toContain("invalid message payload");
    expect(sock.connected).toBe(true);
  });

  it("reconnects with backoff after quick close", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date("2024-01-01T00:00:00Z"));

    const sock = new Socket(
      false,
      () => undefined,
      () => undefined,
      () => undefined,
      "ws://example"
    );
    const ws = MockWebSocket.instances[0];

    vi.advanceTimersByTime(1);
    ws.triggerClose();
    expect(sock.pauseSeconds).toBe(2);
    expect(MockWebSocket.instances).toHaveLength(1);

    vi.advanceTimersByTime(1999);
    expect(MockWebSocket.instances).toHaveLength(1);

    vi.advanceTimersByTime(1);
    expect(MockWebSocket.instances).toHaveLength(2);
  });
});

it("caps retries, resets after a stable connection, and cancels pending retries", () => {
  vi.useFakeTimers();
  const sock = new Socket(
    false,
    () => undefined,
    () => undefined,
    () => undefined,
    "ws://example"
  );
  for (let i = 0; i < 10; i++) {
    MockWebSocket.instances[MockWebSocket.instances.length - 1]?.triggerClose();
    expect(sock.pauseSeconds).toBeLessThanOrEqual(30);
    vi.advanceTimersByTime(sock.pauseSeconds * 1000);
  }
  expect(sock.pauseSeconds).toBe(30);
  MockWebSocket.instances[MockWebSocket.instances.length - 1]?.triggerOpen();
  vi.advanceTimersByTime(10000);
  MockWebSocket.instances[MockWebSocket.instances.length - 1]?.triggerClose();
  expect(sock.connected).toBe(false);
  expect(sock.pauseSeconds).toBe(2);
  const count = MockWebSocket.instances.length;
  sock.disconnect();
  vi.advanceTimersByTime(60000);
  expect(MockWebSocket.instances).toHaveLength(count);
});
it("retries immediately on resume without leaving an old retry timer", () => {
  vi.useFakeTimers();
  const sock = new Socket(
    false,
    () => undefined,
    () => undefined,
    () => undefined,
    "ws://example"
  );
  MockWebSocket.instances[0].triggerClose();
  sock.reconnect();
  expect(MockWebSocket.instances).toHaveLength(2);
  MockWebSocket.instances[1].triggerOpen();
  vi.advanceTimersByTime(60000);
  expect(MockWebSocket.instances).toHaveLength(2);
  sock.disconnect();
});

it("times out a stalled handshake and retries with backoff", () => {
  vi.useFakeTimers();
  const retry = vi.fn();
  const sock = new Socket(
    false,
    () => undefined,
    () => undefined,
    () => undefined,
    "ws://example",
    undefined,
    retry
  );
  vi.advanceTimersByTime(10000);
  expect(MockWebSocket.instances[0].closeCalled).toBe(true);
  expect(retry).toHaveBeenCalledWith(2);
  vi.advanceTimersByTime(2000);
  expect(MockWebSocket.instances).toHaveLength(2);
  sock.disconnect();
});
