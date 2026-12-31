# Neoroute Streams — Design & Progress

## Done (`feat/streams`)
- Eliminated triple marshaling in `messages.go` (`messageEvent` / `messageResponse` now build headers with `msgp.Append*` and return `net.Buffers` without copying payload data).
- Switched server `Adapter.Send`, `Router.Handle`, `testing_router.go`, `transporter/websocket`, and `transporter/http` to `net.Buffers` (zero-copy writes; all tests passing).

## Finalized Streams Design

### 1. API (Unidirectional Only)
No bidirectional streams — keeps every transport (HTTP, WebSocket, Unix socket, WebTransport) consistent and avoids half-close complexity.

- **Server** (using `neoroute.Empty` when metadata/response is omitted):
  - `RouteStreamIn[RQ, RS](route, func(c *InCtx[D, RQ, RS], r io.Reader) error, opts...)`
    - Client sends `(Req, stream)` -> server reads `r`, returns `c.Response(res)` / `c.Ok()` / `neoroute.NewError(...)`.
    - Supports **early rejection/response**: returning before EOF closes the stream so the client stops uploading immediately.
  - `RouteStreamOut[RQ, M](route, func(c *OutCtx[D, RQ, M]) error, opts...)`
    - Client sends `Req` -> server validates (can return `neoroute.NewError(...)`), sends `Meta` (`M`), and writes raw bytes via `c.Write(p)`.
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

### 3. Flow Control & Shared Package (`neostream/`)
- Put `streamWriter`, `streamReader`, and stream frame encode/decode helpers in a self-contained `neostream/` package (only stdlib + `tinylib/msgp`) so server and `client/sdk` can share it.
- **Multiplexed transports (WebSocket, Unix socket)**: credit-based per-stream flow control.
  - Defaults (overridable via `RouteOptions` / `RequestOptions`): `StreamWindowSize = 256 KB`, `StreamChunkSize = 32 KB`, `MaxRequestSize` caps total stream size.
  - `streamWriter` pauses only that stream's `Write()` when `window == 0` and sends `net.Buffers{hdr, chunk}` (zero copy).
  - `streamReader` queues up to `maxWindow` without blocking the WS read loop, sends `StreamWindow` (+delta) at ~50% consumed, and resets the stream if a peer exceeds credit.
- **HTTP**: bypasses credit flow control and streams directly from `r.Body` (`StreamIn`) / to `http.ResponseWriter` (`StreamOut`).

### 4. Router & Session Execution
- Refactor `Router.Handle` to take a `ResponseWriter` (`Send(net.Buffers) error`, which `WebSocketAdapter` already satisfies; HTTP wraps `http.ResponseWriter`).
- `Session` tracks active streams by `streamId` and closes all of them on disconnect so blocked `Read`/`Write` calls unblock immediately.

## Next Steps
1. Refactor `Router.Handle` to take `ResponseWriter` (root + `transporter/websocket` + `transporter/http`).
2. Implement `neostream/` (`streamWriter`, `streamReader`, frame helpers + tests).
3. Implement `neoroute.Empty`, `InCtx`, `OutCtx`, `RouteStreamIn`, `RouteStreamOut` on the server.
4. Implement client SDK (`SendStreamIn`, `SendStreamOut`) + `neoschema` / `neogen` support.
5. Unix socket transporter, then Neogen exclusions/custom type registry, then Neoroute Java.
