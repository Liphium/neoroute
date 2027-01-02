# Neoroute v3 & Streams — Design & Progress

## Done (`feat/streams`)

- Eliminated triple marshaling in `messages.go` (`messageEvent` / `messageResponse` now build headers with `msgp.Append*` and return `net.Buffers` without copying payload data).
- Switched server `Adapter.Send`, `Router.Handle`, `testing_router.go`, `transporter/websocket`, and `transporter/http` to `net.Buffers` (zero-copy writes; all tests passing).

## v3 Protocol & Streams Design

### 1. API (Unidirectional Only)

No bidirectional streams — keeps every transport (HTTP, WebSocket, Unix socket, WebTransport) consistent and avoids half-close complexity.

- **Server** (using `neoroute.Empty` when metadata/response is omitted):
  - `RouteStreamIn[RQ, RS](route, func(c *InCtx[D, RS], req RQ) error, opts...)`
    - Client sends `(Req, stream)` → server reads via `c.Read(p)` (`InCtx` implements `io.Reader`), returns `c.Response(res)` / `c.Ok()` / `neoroute.NewError(...)`.
    - Supports **early rejection/response**: returning before EOF terminates the upload so the client stops sending (immediate on multiplexed transports, best-effort on HTTP).
    - Client abort, `StreamClose(isError=true)`, or disconnect before clean `StreamClose` returns a non-`io.EOF` error from `c.Read()` so handlers never commit truncated data.
  - `RouteStreamOut[RQ, M](route, func(c *OutCtx[D, M], req RQ) error, opts...)`
    - Client sends `Req` → server validates (can return `neoroute.NewError(...)`), sends `Meta` (`M`), and writes raw bytes via `c.Write(p)` (`OutCtx` implements `io.Writer`).
    - When `M` is `neoroute.Empty`, metadata is auto-sent lazily on the **first `c.Write()`** or on **clean handler return** (never before validation, so route rejections stay normal error responses).
    - `c.Write(p)` sends immediately (splitting at `min(remainingBytes, StreamChunkSize, availableCredit)`) so both bulk transfers and low-latency streaming work.
- **Client**:
  - `SendStreamOut(ctx, route, req, opts...) (res, io.ReadCloser, error)`
  - `SendStreamIn(ctx, route, req, reader, opts...) (res, error)` — stops reading on cancel or early server response; caller owns and closes `reader`.

### 2. v3 Wire Protocol (Breaking Change — Unified Flat Frames)

Every frame in **both directions** is a flat MessagePack array `[type, fields...]` — no outer `[msgType, bin(inner)]` wrapper, zero-copy via `net.Buffers{hdr, payload}`, and self-delimiting across WebSocket, Unix socket, and HTTP.

| Type | Name           | MessagePack Tuple                 | Field Types                         |
| :--- | :------------- | :-------------------------------- | :---------------------------------- |
| `0`  | `Request`      | `[0, id, route, data]`            | `int`, `int`, `str`, `bin`          |
| `1`  | `Response`     | `[1, id, hasData, isError, data]` | `int`, `int`, `bool`, `bool`, `bin` |
| `2`  | `Event`        | `[2, name, data]`                 | `int`, `str`, `bin`                 |
| `3`  | `StreamChunk`  | `[3, streamId, data]`             | `int`, `int`, `bin`                 |
| `4`  | `StreamClose`  | `[4, streamId, isError, errMsg]`  | `int`, `int`, `bool`, `str`         |
| `5`  | `StreamWindow` | `[5, streamId, delta]`            | `int`, `int`, `int`                 |

- **No `StreamOpen` handshake**: calling a stream route implicitly opens the stream using the `Request`'s `id` as `streamId`.
- **Stream IDs**: client-generated monotonic ints (not reused while active or in-flight). Duplicate active `streamId`s are rejected; late `StreamChunk`/`StreamWindow` frames for closed/unknown `streamId`s are silently ignored.
- **Frame boundaries**: WebSocket sends 1 frame per binary message; Unix socket and HTTP send sequential self-delimiting MessagePack frames on the stream. Max `StreamChunk` payload is `StreamChunkSize`.

### 3. Stream Lifecycle & Terminal States

| Operation                      | Expected Sequence                                                                                       |
| :----------------------------- | :------------------------------------------------------------------------------------------------------ |
| **Upload (`StreamIn`)**        | `Request` → (`StreamWindow` on mux) → `StreamChunk`* → `StreamClose(isError=false)` → `Response`        |
| **Early upload response**      | `Request` → ... → `Response` (terminates upload, stops further writes)                                  |
| **Download (`StreamOut`)**     | `Request` → (`StreamWindow` on mux) → `Response` (meta) → `StreamChunk`* → `StreamClose(isError=false)` |
| **Rejected download**          | `Request` → `Response(isError=true)` (no stream opened)                                                 |
| **Failed download after meta** | `Response` (meta) → `StreamChunk`* → `StreamClose(isError=true, errMsg)` (surfaced by client reader)    |

- **EOF vs disconnect**: only `StreamClose(isError=false)` produces `io.EOF`. Any disconnect or underlying transport EOF before `StreamClose` must produce a non-`io.EOF` error.
- **Cancellation is transport-specific**:
  - **Multiplexed (WebSocket, Unix socket)**: closing the download `io.ReadCloser` or aborting an upload sends `StreamClose(isError=true)` to cancel/unblock the peer.
  - **HTTP**: closing the response body or cancelling `ctx` cancels the HTTP stream; early upload rejection is best-effort.

### 4. Shared Protocol Meta-Layer (`pkg/shared`)

All wire protocol encoding/decoding, frame abstractions, and stream machinery live in `pkg/shared` (stdlib + `tinylib/msgp` only), hiding raw MessagePack reading/writing from server, `client/sdk`, and transporters:

- **Frame layer**: `FrameWriter` (`WriteFrame(net.Buffers) error`) and `FrameReader` / `FrameConn` interfaces, plus zero-copy frame encoders/decoders and header/size limit helpers.
- **Buffer ownership**: `FrameWriter.WriteFrame` must finish consuming the supplied `net.Buffers` before returning (or copy internally if a transport is async), preserving Go's `io.Writer` contract.
- **Stream layer**: `StreamWriter`, `StreamReader`, and credit-based flow control shared identically between server and `client/sdk`.

### 5. Flow Control, Limits & Transporter Integration

- **Flow control** (in `pkg/shared`, enabled on multiplexed transports):
  - Defaults (overridable via `RouteOptions` / `RequestOptions`): `StreamWindowSize = 256 KB`, `StreamChunkSize = 32 KB`, `MaxStreamSize` caps total `StreamIn` bytes (`<= 0` unlimited; does not cap `StreamOut`), `MaxConcurrentStreams = 16` per session.
  - Multiplexed streams start with `0` credit; the receiver grants the initial window via `StreamWindow` (uploads: 1 RTT after request validation; downloads: client can send `StreamWindow` immediately after `Request`).
  - Writer splits writes at `min(remainingBytes, StreamChunkSize, availableCredit)`, pauses only that stream's `Write()` when `availableCredit == 0` (**never** holding the connection send lock while waiting for credit), and writes `net.Buffers{hdr, chunk}` (zero copy).
  - Reader queues up to `maxWindow` without blocking the read loop, replenishes credit via `StreamWindow` (+delta) at ~50% consumed, rejects `delta <= 0` or credit overflow, and resets/closes the stream if a peer exceeds credit.
  - `ReadTimeout` on stream routes acts as an idle / per-chunk timeout rather than a whole-transfer deadline.
- **Transporters** implement the `pkg/shared` frame interfaces:
  - **Multiplexed (WebSocket, Unix socket)**: enable credit-based flow control, dispatch incoming frames by `type`/`streamId`, and run stream handlers concurrently so the read loop stays unblocked.
  - **HTTP**: reads/writes frames directly over `r.Body` (`StreamIn`) and `http.ResponseWriter` (`StreamOut`), flushes via `http.Flusher` after frame writes, and disables `StreamWindow` flow control (TCP/HTTP handles per-request backpressure).

### 6. Router & Session Execution

- Refactor `Router.Handle` to operate on `pkg/shared` frame abstractions (`FrameWriter` / decoded request) instead of raw `io.Reader` + `net.Buffers` return values.
- `Session` tracks active streams by `streamId` (enforcing `MaxConcurrentStreams`) and closes all of them on disconnect so blocked `Read`/`Write` calls unblock immediately.

## Next Steps

1. Migrate protocol encoding/decoding + frame meta-layer (`0..5` flat v3 frames, `FrameWriter`/`FrameReader`) into `pkg/shared` with tests.
2. Implement stream machinery (`StreamWriter`, `StreamReader`, flow control) in `pkg/shared` with tests.
3. Update `Router`, `Session`, `transporter/websocket`, and `transporter/http` to use the v3 `pkg/shared` frame layer + add `neoroute.Empty`, `InCtx`, `OutCtx`, `RouteStreamIn`, `RouteStreamOut`.
4. Update `client/sdk` to v3 frames + add `SendStreamIn` / `SendStreamOut` + `neoschema` / `neogen` support.
5. Unix socket transporter, then Neogen exclusions/custom type registry, then Neoroute Java.
