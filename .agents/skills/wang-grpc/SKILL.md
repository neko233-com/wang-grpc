---
name: wang-grpc
description: "Use gRPC wire framing, HPACK and bounded unary cleartext HTTP/2 helpers."
---

<!-- wang-library-agent-skill:v1 -->
# wang-grpc

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-grpc`, manifest version `0.5.0`, entry `src/lib.wang`.
- Source revision: `8f089bc32b8b4cddedf3decfa22256edae34bce8` (reviewed source, not a release tag).
- Catalog source evidence: `dc89ad31d2c408273b1adba014f5e2d94307d511` (historical proof may differ from the source revision).
- Declared dependency aliases: bytes. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `grpc = { git = "https://github.com/neko233-com/wang-grpc", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import grpc;`. Do not silently update an existing lock.

## Choose the API

`EncodeFrame`, `DecodeFrame`, `HpackEncode`, `HpackDecode`, `NewHttp2Connection`, `NewH2cClient`, `HpackHuffmanDecodeChecked`, `NewH2cClientBounded`, `H2cUnaryCall`, `H2cClose`

- Check frame and status results; use atomic checked connection/stream windows and validate full peer SETTINGS before ACK. Exercise only isolated local h2c fixtures.
- Use checked Huffman result for strict decoding; HPACK rejects malformed prefix/string, field names, EOS/padding and table/order/header budgets without partial headers.
- Prefer NewH2cClientBounded with a trusted numeric IPv4 endpoint and a 1–60000 ms deadline; check Connected/LastError, then inspect UnknownOutcome after dispatch and reconcile instead of replaying. Always H2cClose.

## Boundaries

- No TLS, full HTTP/2 or streaming/real-server guarantee; retryability metadata is not automatic replay.
- Block-local dynamic compression only; 64 KiB wire/list, 256 fields, table <=4096.
- Legacy DNS-capable NewH2cClient may trap in its blocking dial; bounded constructor does not cover DNS or CPU/scheduler pauses.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/FlowSafety.test.wang`, `tests/Grpc.test.wang`, `tests/HpackSafety.test.wang`, `tests/Resources.test.wang`, `tests/TransportDeadline.test.wang`, `tests/UnaryValidation.test.wang`.
- Example from repo root: `wang test tests/FlowSafety.test.wang --strict -j 1` and `wang test tests/FlowSafety.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.

## Strict finite server-stream collection

H2cServerStreamCollect shares unary transport with strict initial HTTP status/gRPC media and terminal status/trailer rules. Caller caps ≤128 messages/256KiB each/1MiB envelope; owned ordered raw bytes only after complete terminal success, no partial result or automatic retry. Known nonzero remote status separate from UnknownOutcome after malformed/transport loss. Finite completed-response collection, not incremental streaming, TLS or concurrent multiplexing. Run WANG_GATE_COMPILER=wang python3 -B integration/RunServerStreamPeer.py for independent 17-mode loopback peer.
