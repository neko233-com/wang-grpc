---
name: wang-grpc
description: "Use strict gRPC wire framing, HPACK, bounded unary and finite server-stream h2c collection."
---

<!-- wang-library-agent-skill:v1 -->
# wang-grpc

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-grpc`, manifest version `0.5.0`, entry `src/lib.wang`.
- Source revision: `633e4e06690e13e099afebbba1db41763ce478a3` (reviewed source, not a release tag).
- Catalog source evidence: `633e4e06690e13e099afebbba1db41763ce478a3` (historical proof may differ from the source revision).
- Declared dependency aliases: bytes. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `grpc = { git = "https://github.com/neko233-com/wang-grpc", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import grpc;`. Do not silently update an existing lock.

## Choose the API

`EncodeFrame`, `DecodeFrame`, `HpackEncode`, `HpackDecode`, `NewHttp2Connection`, `NewH2cClient`, `HpackHuffmanDecodeChecked`, `NewH2cClientBounded`, `H2cUnaryCall`, `H2cClose`, `H2cServerStreamCollect`

- Check frame and status results; use atomic checked connection/stream windows and validate full peer SETTINGS before ACK. Exercise only isolated local h2c fixtures.
- Use checked Huffman result for strict decoding; HPACK rejects malformed prefix/string, field names, EOS/padding and table/order/header budgets without partial headers.
- Prefer NewH2cClientBounded with a trusted numeric IPv4 endpoint and a 1–60000 ms deadline; check Connected/LastError, then inspect UnknownOutcome after dispatch and reconcile instead of replaying. Always H2cClose.
- H2cServerStreamCollect shares unary transport; returns ordered owned raw messages only after valid terminal status, caps ≤128 messages/256KiB each/1MiB envelope; strict initial HTTP status/gRPC media and terminal trailers, known remote status separate from UnknownOutcome. Run WANG_GATE_COMPILER=wang python3 -B integration/RunServerStreamPeer.py for independent 17-mode loopback peer.

## Boundaries

- No TLS, full HTTP/2, incremental delivery or real-server guarantee; finite bounded collect, no partial success or replay.
- Block-local dynamic compression only; 64 KiB wire/list, 256 fields, table <=4096.
- Legacy DNS-capable NewH2cClient may trap in its blocking dial; bounded constructor does not cover DNS or CPU/scheduler pauses.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/FlowSafety.test.wang`, `tests/Grpc.test.wang`, `tests/HpackSafety.test.wang`, `tests/Resources.test.wang`, `tests/ServerStream.test.wang`, `tests/TransportDeadline.test.wang`, `tests/UnaryValidation.test.wang`.
- Example from repo root: `wang test tests/FlowSafety.test.wang --strict -j 1` and `wang test tests/FlowSafety.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.
