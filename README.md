# wang-grpc

English | [简体中文](README-CN.md)

gRPC wire helpers for Wang, built on `wang-bytes`.

## Features
- Framing `[compressed:1][length:4 BE][payload]`
- `EncodeFrame` / `DecodeFrame` / `EncodeStream` / `DecodeStream`
- `MethodPath`, 17 status codes via `StatusName` / `StatusCode`, `IsRetryable`, `HttpStatusForGrpc`
- HTTP/2 (RFC 7540): `Http2EncodeFrame` / `Http2DecodeFrame` / `Http2DecodeStream`, SETTINGS (`Http2SettingsFrame`, `Http2ParseSettings`), PING, WINDOW_UPDATE, RST_STREAM, GOAWAY, client preface, frame type names
- HPACK (RFC 7541): full 61-entry static table, RFC Huffman encoder/decoder, integer/string codecs, indexed/literal/incremental-indexing/never-indexed representations, dynamic table with size updates and eviction
- h2c TCP transport: `NewH2cClientBounded(addr, timeoutMs)` (recommended numeric IPv4 prior-knowledge preface + SETTINGS handshake) or legacy `NewH2cClient(addr)`, `H2cUnaryCall(transport, path, authority, payloadHex)` (HEADERS + DATA + trailers aggregation, SETTINGS/PING/WINDOW_UPDATE handling) and `H2cClose`; verified live on loopback against an HTTP/2 server fixture.
- HTTP/2 connection state machine: `NewHttp2Connection`, `Http2OpenStream`, `Http2AcceptPeerStream`, `Http2GrantSend`, `Http2ApplyWindowUpdate`, `Http2ApplyPeerInitialWindow`, `Http2SetPeerMaxFrameSize`, `Http2ConsumeRecv`, `Http2ReplenishRecv`, `Http2ResetStream`, `Http2CloseStream`, `Http2StartGoAway` (per-stream/connection flow-control windows, SETTINGS delta, frame-size caps, stream lifecycle)
- gRPC-over-HTTP/2: `GrpcRequestHeaders`, `GrpcResponseHeaders`, `GrpcTrailerHeaders`, `Http2GrpcRequestHeadersFrame`, `Http2GrpcMessageFrame`, `HpackEncode` / `HpackDecode`

## Test
```bash
wang test tests/Grpc.test.wang
wang test --native tests/Grpc.test.wang
```

## Resources

- `src/resources/manifest.json`; `src/Resources.wang`: `ManifestJson`, `ValidateManifest`, `ValidateFrames(text)`
- `tests/resources/frames.hex`: frame fixtures loaded via `io.read_all`; `tests/Resources.test.wang` validates manifest and frames
- Helpers: `ContentType()`, `TimeoutHeader(ms)`

The bounded h2c TCP path is implemented; TLS remains outside scope.

## Bounded h2c unary result contract

`H2cUnaryCall` now returns `Ok = true` only after HTTP 200, an explicit
terminal `grpc-status: 0`, END_STREAM, and exactly one complete uncompressed
gRPC message. `MessageHex` retains the full five-byte-prefixed frame for
compatibility. Nonzero gRPC status returns `Ok = false`, `Error = "grpc_error"`,
and the original numeric status (0–16) plus grpc-message. Invalid or absent
status uses -1; malformed results never return a partial message as success.
`Transport.ValidateUnaryResponse` allows deterministic validation of a
collected status and body without a socket.

The transport bounds received HTTP/2 frames to the local maximum, request
DATA to the peer frame/window limit, and a response envelope to 65,535 bytes.
It accounts for connection and stream receive windows and emits WINDOW_UPDATE
for consumed DATA. Unsupported continuation, padding, priority and server
push fail explicitly. This remains a sequential prior-knowledge h2c unary
client, not a general HTTP/2 or gRPC implementation. No TLS, compression, streaming, cross-header-block HPACK state guarantee, or complete metadata/content-type validation is claimed.

`NewH2cClientBounded("127.0.0.1:50051", 1500)` uses a numeric IPv4 endpoint and a 1–60,000 ms monotonic deadline across dial and handshake, then a fresh deadline per unary operation. Socket I/O uses recoverable nonblocking byte windows and polling; timeout, EOF and send/poll errors close the transport. Inspect `Connected` and `LastError` on construction. Legacy `NewH2cClient` retains blocking DNS-capable dial semantics (which can trap and has no bounded DNS/connect guarantee); subsequent handshake/operation I/O uses 5,000 ms deadlines. Use the bounded constructor for trusted numeric h2c endpoints. The deadline bounds deliberate I/O waiting, not scheduler or CPU pauses.

`CallResult.UnknownOutcome` is false for pre-dispatch validation and validated terminal success or gRPC error. Once request dispatch is attempted, transport or malformed-response failure returns true and closes the connection. No automatic retry or replay occurs; false does not establish an application-level idempotency guarantee. The caller must reconcile unknown outcomes before retrying externally. The first received server frame must be non-ACK SETTINGS. Request path, authority and payload have explicit byte/hex limits in addition to peer frame/window limits.

Earlier local Wang 1.0.9 macOS arm64 baseline: 13/13 VM tests and 13/13 native tests
(8 existing + 5 new, including loopback valid and missing-status results).

## Canonical compiler and ownership migration

The 179 legacy declaration tokens were migrated to `const`. The bytes
dependency is locked to exact public main commit
`44e15f7b388dbb69010033fe22d0ef0464b548de` in the tracked v2 lock;
the unused general wang-json dependency was removed. Resource manifest
validation uses bounded raw JSONWire scanning (64 KiB, depth 16, 4,096 tokens,
256 keys/object; rejects decoded duplicate keys) and exact top-level fields,
without interpreting JSON paths or coercing numeric versions.

HPACK dynamic table owns insertion/eviction; indexed output is an independent
small header value and integer decoding returns a typed value/position rather
than a borrowed output list. Connection flow and transport carry own their
mutations; the module-level call APIs remain unchanged. Strict package and
all three fixture consumer checks, 13 VM and 13 native cases passed on current
macOS, including RFC HPACK vectors, flow state, malformed frames and actual
local h2c mock with valid/missing trailers. No real gRPC server, TLS, full
HTTP/2, general streaming, Linux or production acceptance.

### Checked flow-control and SETTINGS

Window arithmetic widens to signed int64 before validating signed int32
bounds. Rejecting an invalid stream or connection window operation leaves
all flow windows unchanged; initial-window SETTINGS first validates every
open stream, including negative windows, then applies. Incoming server
SETTINGS validates full payload shape, stream zero and ACK body, each
supported entry (including repeated intermediate initial-window values),
rejects server ENABLE_PUSH and unrepresentable/invalid frame values, and
only commits final supported settings when all are valid. Invalid handshake
settings close without an ACK; invalid in-call settings abort. Unknown
setting IDs are ignored; this remains the limited unary h2c implementation.
New stream IDs stop at the 31-bit maximum; local receive window starts at
the default independent of the remaining connection window.

Four new VM/native focused cases and three affected previous flow/h2c cases
each pass; signed limits, multi-stream atomicity, repeated invalid SETTINGS,
actual loopback no-ACK rejection and valid ACK. Strict package and new
consumer checks pass. No full HTTP/2, real service, TLS or cross-platform claim.

### Checked bounded HPACK decode

`HpackDecode` validates ASCII hex once and decodes into a byte window; the
block-local trie avoids repeated per-bit full-table searches. Prefix integers
reject truncated/overflow/overlong continuations. Strings have typed internal
results, not sentinel text; `HpackHuffmanDecodeChecked(hex, maxOutputBytes)`
exposes explicit success/error for UTF-8 Huffman text, rejecting EOS symbols,
invalid terminal padding and output overflow. The compatibility string-only
Huffman helper returns empty on failure and must not be used for validation.

Limits: 64 KiB encoded block, 64 KiB decoded header list (including name/value
byte lengths + 32 bytes per field), 256 fields, dynamic table ≤4,096 bytes and
at most two ordered size updates before fields. Invalid dynamic indexes,
malformed field names/control characters and invalid UTF-8 fail without
publishing partial headers. This is a conservative UTF-8 HTTP/2 field subset;
dynamic state is block-local, not a complete connection-scoped HPACK
implementation. No runtime or cross-block compression guarantee.

Four new VM/native cases each (VM targeted across runs), plus affected prior
RFC HPACK vectors and h2c mock regressions 5/5 each. Actual malformed local
h2c block closes without partial response. Strict package and new consumer
checks passed. No real gRPC server, TLS, streaming or full HTTP/2 signoff.

## Recoverable deadline acceptance

Three focused VM/native local TCP cases cover invalid bounded endpoints, invalid timeout, stalled/closed handshake, pre-dispatch invalid payload, stalled and truncated response, closed no-replay follow-up, and split binary frame success. Strict package and fixture ownership checks pass. These are synthetic h2c peers, not a real gRPC deployment or TLS interoperability test.
