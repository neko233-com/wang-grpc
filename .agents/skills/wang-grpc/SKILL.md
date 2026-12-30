---
name: wang-grpc
description: "Use strict gRPC wire framing, HPACK, bounded unary and finite server-stream h2c collection."
---

# wang-grpc

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-grpc`, manifest version `0.5.0`, entry `src/Lib.wang`.
- Source revision: `b683ff523ecc9e17b8f255c877e67de019bf3a5e` (reviewed source, not a release tag).
- Catalog source evidence: `0ea5243fcd2d136841dbcecc7032ac838c8f2b1d` (historical proof may differ from the source revision).
- Declared dependency aliases: bytes. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `Grpc = { git = "https://github.com/neko233-com/wang-grpc", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import Grpc;`. Do not silently update an existing lock.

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

- Root new `NewH2OnTrustedWire` borrowed fresh factory and private owned framing engine, not TLS/identity certification. Explicit h2c compatibility preserved; targeted mock1/1 + adjacent10/10 each VM/native. Optional verified HTTPS child actual stock0 installed synthetic20/20 exact h2 ALPN and server identity, no downgrade/replay/bearer/mTLS. Read child skill and exact lock/receipt, no real service.

- Current canonical source b683ff523ecc9e17b8f255c877e67de019bf3a5e, strict retirement compiler19f2689 CWANG=0: Root strict ownership clean and 27 total local protocol VM cases passed (19 initial, then affected Grpc6 and Resources2 after exact source/fixture correction); old case manifest entry rejected. Optional TLS strict exact fully local graph 8/261/37 ownership clean; ByteCodec lock 94fe4c30a81dac6bc4d8e22e3858f6cc3855a55abf1149d4724d519a9eeb36c3 from exact e5fda831df8bcdfb8f518cdf58fb2223ad042fce. No new native/TLS live peer claim. Historical peer/platform proofs remain separately scoped.
