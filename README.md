# wang-grpc

English | [简体中文](README-CN.md)

gRPC wire helpers for Wang, built on `wang-bytes`.

## Features
- Framing `[compressed:1][length:4 BE][payload]`
- `EncodeFrame` / `DecodeFrame` / `EncodeStream` / `DecodeStream`
- `MethodPath`, 17 status codes via `StatusName` / `StatusCode`, `IsRetryable`, `HttpStatusForGrpc`
- HTTP/2 (RFC 7540): `Http2EncodeFrame` / `Http2DecodeFrame` / `Http2DecodeStream`, SETTINGS (`Http2SettingsFrame`, `Http2ParseSettings`), PING, WINDOW_UPDATE, RST_STREAM, GOAWAY, client preface, frame type names
- HPACK (RFC 7541): full 61-entry static table, RFC Huffman encoder/decoder, integer/string codecs, indexed/literal/incremental-indexing/never-indexed representations, dynamic table with size updates and eviction
- h2c TCP transport: `NewH2cClient(addr)` (prior-knowledge preface + SETTINGS handshake), `H2cUnaryCall(transport, path, authority, payloadHex)` (HEADERS + DATA + trailers aggregation, SETTINGS/PING/WINDOW_UPDATE handling) and `H2cClose`; verified live on loopback against an HTTP/2 server fixture.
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
client, not a general HTTP/2 or gRPC implementation. No TLS, compression,
streaming, deadlines, cross-header-block HPACK state guarantee, or complete
metadata/content-type validation is claimed. Underlying Net I/O errors can
still trap; the caller is responsible for timeout policy.

Local Wang 1.0.9 macOS arm64: 13/13 VM tests and 13/13 native tests
(8 existing + 5 new, including loopback valid and missing-status results).
