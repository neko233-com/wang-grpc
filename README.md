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
push fail explicitly. This is the historical unary acceptance boundary; the shared current
transport additionally verifies initial metadata and supports finite
server-stream collection as specified below. Still no TLS, compression,
incremental streaming, cross-header-block HPACK state guarantee, or full HTTP/2.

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

## Strict initial metadata and finite server-stream collection

`H2cUnaryCall` and new `H2cServerStreamCollect(client,path,authority,
payloadHex,maxMessages,maxMessageBytes,maxEnvelopeBytes)` share one checked
prior-knowledge sequential h2c transport. An initial header block must have
one valid `:status` before regular headers and one gRPC content-type
(`application/grpc` or `application/grpc+<ASCII token>` without parameters;
the raw payload format remains caller-owned). Optional grpc-encoding must
be identity. Terminal trailers require one explicit canonical grpc-status
0–16, END_STREAM, no pseudo headers/repeated status/content-type; optional
grpc-message is bounded raw header text. Trailers-only remote errors are
accepted, duplicate/header-phase violations fail closed. DATA on a different
stream or END_STREAM without terminal status is rejected. No CONTINUATION,
padding, priority, push, compression or cross-block HPACK state guarantee.

Request target must be nonempty root-relative visible ASCII (no fragment,
query or backslash); authority is nonempty visible ASCII excluding URI
delimiters/userinfo and control/space. Existing size/hex limits and separately
trusted endpoint policy remain. Invalid local request/response limits are
refused before dispatch. Legal prior unary calls retain framed `MessageHex`
and exactly one response message under the existing 65,535-byte envelope.

`ServerStreamResult.Messages` is an owned ordered `List<bytes>` for zero or
more complete uncompressed raw messages. Limits: caller 1–128 messages,
0–256 KiB per payload, 5 bytes–1 MiB total encoded gRPC envelope; additional
128 KiB cumulative HTTP/2 frame/control overhead, max 4,096 frames and the
existing shared 1–60,000 ms transport deadline. Frame fragments and arbitrary
gRPC envelope splits are collected and validated once, including empty/raw
NUL/non-UTF-8 messages. Complete terminal HTTP200/grpc-status0 is required
before publishing data. A nonzero validated grpc-status is a known error
with empty Messages (even after valid prefix); malformed/truncated/overcap
or transport/timeout after dispatch returns UnknownOutcome=true with empty
Messages and closes. Never replay automatically.

This is **finite completed-response collection**, not live incremental
server streaming, client/bidirectional streaming, concurrent streams,
compression or TLS. Envelope/control limits are logical byte caps, not a
process RSS or throughput claim. Caller owns credentials, endpoint trust,
message schema and external retry/reconciliation.

Wang 1.0.10 Mac arm64 compiler SHA256
`b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed`: strict
package/consumer, new pure2/2 VM/native each, adjacent UnaryValidation5/5,
TransportDeadline3/3, malformed HPACK local1/1 each; independently implemented
Python raw TCP HTTP/2 peer actual 17 modes VM/native each (split envelope,
empty, known/trailers-only error, metadata phase/content-type, duplicates,
missing status, compression, size/count/total/truncation, wrong stream, timeout,
invalid-before-dispatch and no replay). Run `WANG_GATE_COMPILER=wang python3 -B
integration/RunServerStreamPeer.py`. No real gRPC server/TLS/full HTTP2,
platform/performance acceptance.

Exact cold public installed stream API proof: `WANG_GATE_COMPILER=wang bash integration/RunInstalledStreamPeer.sh 633e4e06690e13e099afebbba1db41763ce478a3` acquires reviewed grpc+bytes44e15f7 roots into fresh temporary WANG_HOME, exact v3 lock SHA256 `d078ed1f67dbaed527ae94adb638bb348740a83a9ac87b3b732513b32bf1e17d`. Wang1.0.10 compiler b0f1664c strict7 modules/205 functions/25 structs, Git disabled afterward, nested installed `wang test` list JSON1/1 plus VM/native1/1, independent ordinary installed app TCP fragmented/empty/error modes VM/native3/3 each. Lock unchanged, own scratch cleaned; source-only initial 17-mode proof remains separate. No real remote/TLS claim.

### Trusted wire framing boundary

`TrustedH2WireFactory.Open(absoluteDeadline)` returns one fresh independently
owned `TrustedH2Wire`; the framing engine borrows but never retains the
factory. `NewH2OnTrustedWire` exposes only `TrustedH2Connection` operations
with immutable HTTPS scheme and exact bound authority, private engine and
owned read buffers. This API **does not certify TLS or remote identity**;
caller-supplied wires are a trusted embedding boundary, not a credential or
security assertion. The original explicit h2c local APIs remain separate.
Existing framing/flow/unary/finite stream logic is reused, no retry. A failed
wire/stream closes when outcome is unknown; one owner, synchronous deadline,
not concurrent cancellation. Strict stock0 new pure mock1/1 plus directly
adjacent deadline/unary/stream10/10 each VM/native. Optional native verified
TLS adapter separate below when available.

Optional [verified HTTPS child](https/README.md) uses compiler-owned exact native TLS1.3 h2 ALPN, independent certificate name/numeric dial/DER trust and private fixed-authority engine. Root explicit h2c remains separate; no fallback, replay, bearer/mTLS or full gRPC claim. Source preflight and actual stock0 exact cold installed independent synthetic TLS/H2 native20/20 passed, Git-only PATH and unchanged three-row lock, no external archive/compiler. AArch64 Kiri amd64 target guest; no real service or other target claim.

## Canonical source / 规范源码

Current primary Mac retirement compiler19f2689062bb CWANG=0. Root strict ownership clean and 27 total local protocol VM cases passed (19 initial, then affected Grpc6 and Resources2 after exact source/fixture correction); old case manifest entry rejected. Optional TLS strict exact fully local graph 8/261/37 ownership clean; ByteCodec lock 94fe4c30a81dac6bc4d8e22e3858f6cc3855a55abf1149d4724d519a9eeb36c3 from exact e5fda831df8bcdfb8f518cdf58fb2223ad042fce. No new native/TLS live peer claim. Use Grpc, ByteCodec, GrpcTls and exact `src/Lib.wang`; historical live/native receipts retain their original source/pins.
