# Neoroute Streams — Design & Progress

## Done (`feat/streams`)
- Eliminated triple marshaling in `messages.go` (`messageEvent` / `messageResponse` now build headers with `msgp.Append*` and return `net.Buffers` without copying payload data).
- Switched server `Adapter.Send`, `Router.Handle`, `testing_router.go`, `transporter/websocket`, and `transporter/http` to `net.Buffers` (zero-copy writes; all tests passing).

## Finalized Streams Design

### 1. API (Unidirectional Only)
No bidirectional streams — keeps every transport (HTTP, WebSocket, Unix socket, WebTransport) consistent and avoids half-close complexity.

- **Server** (using `neoroute.Empty` when metadata/response is omitted):
  - `RouteStreamIn[RQ, RS](route, func(c *InCtx[D, RS], req RQ) error, opts...)`
    - Client sends `(Req, stream)` -> server reads via `c.Read(p)` (`InCtx` implements `io.Reader`), returns `c.Response(res)` / `c.Ok()` / `neoroute.NewError(...)`.
    - Supports **early rejection/response**: returning before EOF closes the stream so the client stops uploading immediately. Late in-flight `StreamChunk` frames for closed/unknown `streamId`s are silently ignored.
    - Client abort / `StreamClose(isError=true)` returns a non-`io.EOF` error from `c.Read()` so handlers don't commit truncated data.
  - `RouteStreamOut[RQ, M](route, func(c *OutCtx[D, M], req RQ) error, opts...)`
    - Client sends `Req` -> server validates (can return `neoroute.NewError(...)`), sends `Meta` (`M`, auto-sent for `neoroute.Empty`), and writes raw bytes via `c.Write(p)` (`OutCtx` implements `io.Writer`).
    - `c.Write(p)` sends immediately (splitting only when `len(p) > StreamChunkSize`) so both bulk transfers and low-latency streaming work. Client closing `io.ReadCloser` early sends `StreamClose` to cancel/unblock the handler.
- **Client**:
  - `SendStreamOut(route, req) (res, io.ReadCloser, error)`
  - `SendStreamIn(route, req, reader) (res, error)` (stops reading immediately on early server rejection/error)

### 2. Wire Protocol (Zero-Copy via `net.Buffers`)
- **No `StreamOpen` handshake**: calling a stream route implicitly opens the stream using the request's `id` as `streamId`.
- Existing message types: `Response (0)`, `Event (1)`.
- New stream frames:
  - `StreamChunk (2)`: `[2, streamId, rawBytes]`
  - `StreamClose (3)`: `[3, streamId, isError, errMsg]`
  - `StreamWindow (4)`: `[4, streamId, delta]`

### 3. Shared Package (`pkg/shared`)
- Defines minimal transporter-facing frame interfaces (e.g. `FrameWriter` for writing a `net.Buffers` frame, `FrameReader` for reading frames) that each transporter implements.
- Implements the stream reader/writer, frame encode/decode helpers, and credit-based flow control in `pkg/shared` (stdlib + `tinylib/msgp` only) on top of those interfaces, so server and `client/sdk` share the exact same wire format and stream machinery.

### 4. Flow Control & Transporter Integration
- **Flow control** lives in `pkg/shared` and can be enabled per transport:
  - Defaults (overridable via `RouteOptions` / `RequestOptions`): `StreamWindowSize = 256 KB`, `StreamChunkSize = 32 KB`, `MaxRequestSize` caps total stream size.
  - Writer pauses only that stream's `Write()` when `window == 0` and sends `net.Buffers{hdr, chunk}` (zero copy).
  - Reader queues up to `maxWindow` without blocking the read loop, sends `StreamWindow` (+delta) at ~50% consumed, and resets the stream if a peer exceeds credit.
- **Transporters** implement the `pkg/shared` frame interfaces and handle transport-specific I/O:
  - **Multiplexed transports (WebSocket, Unix socket)**: enable credit-based flow control and dispatch incoming stream frames by `streamId`.
  - **HTTP**: implements the same frame interfaces directly over `r.Body` (`StreamIn`) and `http.ResponseWriter` (`StreamOut`), calls `http.Flusher.Flush()` after frame writes, and disables `StreamWindow` flow control (TCP/HTTP handles per-request backpressure). Mid-stream errors work cleanly via `StreamClose(isError=true)`.

### 5. Router & Session Execution
- Refactor `Router.Handle` to take a `ResponseWriter` (`Send(net.Buffers) error`, which `WebSocketAdapter` already satisfies; HTTP wraps `http.ResponseWriter`).
- `Session` tracks active streams by `streamId` and closes all of them on disconnect so blocked `Read`/`Write` calls unblock immediately.

## Next Steps
1. Refactor `Router.Handle` to take `ResponseWriter` (root + `transporter/websocket` + `transporter/http`).
2. Implement stream support in `pkg/shared` (`streamWriter`, `streamReader`, frame helpers + tests).
3. Implement `neoroute.Empty`, `InCtx`, `OutCtx`, `RouteStreamIn`, `RouteStreamOut` on the server.
4. Implement client SDK (`SendStreamIn`, `SendStreamOut`) + `neoschema` / `neogen` support.
5. Unix socket transporter, then Neogen exclusions/custom type registry, then Neoroute Java.
