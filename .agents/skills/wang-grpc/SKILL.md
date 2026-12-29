---
name: wang-grpc
description: "Use gRPC wire framing, HPACK and bounded unary cleartext HTTP/2 helpers."
---

<!-- wang-library-agent-skill:v1 -->
# wang-grpc

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-grpc`, manifest version `0.5.0`, entry `src/lib.wang`.
- Source revision: `6fe61174960385afdde13f99cd69a8c9d5db37ad` (reviewed source, not a release tag).
- Catalog source evidence: `6fe61174960385afdde13f99cd69a8c9d5db37ad` (historical proof may differ from the source revision).
- Declared dependency aliases: bytes. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `grpc = { git = "https://github.com/neko233-com/wang-grpc", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import grpc;`. Do not silently update an existing lock.

## Choose the API

`EncodeFrame`, `DecodeFrame`, `HpackEncode`, `HpackDecode`, `NewHttp2Connection`, `NewH2cClient`, `HpackHuffmanDecodeChecked`

- Check frame and status results; use atomic checked connection/stream windows and validate full peer SETTINGS before ACK. Exercise only isolated local h2c fixtures.
- Use checked Huffman result for strict decoding; HPACK rejects malformed prefix/string, field names, EOS/padding and table/order/header budgets without partial headers.

## Boundaries

- No TLS, full HTTP/2 or streaming/real-server guarantee; retryability metadata is not automatic replay.
- Block-local dynamic compression only; 64 KiB wire/list, 256 fields, table <=4096.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/FlowSafety.test.wang`, `tests/Grpc.test.wang`, `tests/HpackSafety.test.wang`, `tests/Resources.test.wang`, `tests/UnaryValidation.test.wang`.
- Example from repo root: `wang test tests/FlowSafety.test.wang --strict -j 1` and `wang test tests/FlowSafety.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.
