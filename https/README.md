# wang-grpc-https

Optional bounded gRPC client over verified native TLS1.3, exact negotiated
ALPN h2 from compiler-owned provider. Root gRPC remains TLS-free; explicit
h2c APIs are separate local/compatibility operations, never silent fallback.
No user external archive, compiler, SDK or native library; official
`CWANG=0` only.

`ConnectVerified(numericIpv4Port,trustedName,caDer,timeoutMs)`: independent
trusted numeric dial endpoint and certificate name, copied explicit DER CA
1–16384B, 1–60000ms total admission deadline including TCP+TLS+H2 SETTINGS.
The H2 provider is configured for exact h2; no HTTP1/no-ALPN or plaintext
downgrade. No DNS, system trust store, proxy, client auth, bearer, mTLS or
credential discovery. Fixed HTTPS scheme and authority derived only from
trusted certificate name and canonical dial port. Private engine/transport;
outside callers cannot access raw bytes/socket or assert verified state.

`Client.UnaryCall(path,payloadHex)` returns existing bounded uncompressed
single message semantics (MessageHex retains framed response).
`Client.ServerStreamCollect(path,payloadHex,maxMessages,maxMessageBytes,maxEnvelopeBytes)`
returns finite bounded list only after explicit terminal grpc-status and
valid HTTP/content-type/body; same root flow, framing, HPACK and deadline
logic. No partial successful collection on failure. Max128 messages,
262144B/message, 1MiB envelope, one owner/sequential operation; current
request one DATA frame and no compression, CONTINUATION, streaming sender,
multiplex, arbitrary metadata or full gRPC client claim. The child's TLS
I/O uses 16KiB windows and exact owned read buffers, one absolute deadline
per operation. No automatic retries/reconnect/replay. RST_STREAM, GOAWAY,
truncation, timeout and malformed response close uncertain connection;
known terminal nonzero status preserves the explicit result. `Close`
is idempotent, no hidden retry or background execution; no concurrent
cancellation claim.

The public root trusted-wire factory is a caller-owned embedding boundary,
not a TLS verification assertion. The verified child constructs its own
private fresh TLS factory and does not accept arbitrary wire/provider.

Exact bytes dependency `44e15f7b388dbb69010033fe22d0ef0464b548de`; child
and root share same reviewed gRPC source in a three-row application v3 lock.
Source preflight strict10/352/46, stock0 amd64 static crosslink and external
private engine rejection. Actual exact cold installed native gate below.

`scripts/RunNativeGate.sh` requires reviewed compiler and exact public child
commit; defaults stock0, refuses external archives, independent reviewed
prebuilt peer or explicit offline Go maintainer peer. No live provider,
cluster or user credentials. Go/OpenSSL/Docker only independent test tools,
not application dependencies.

## Actual official stock0 installed native gate

Exact root/HTTPS source `922d49325bb5ce0a52fd57564927068aaa896031`, bytes
`44e15f7b388dbb69010033fe22d0ef0464b548de`, three v3 rows and lock
SHA256 `4cb5770a2afbb47b3773e4d042fa74fe1674e98ad403c5f518574c944afc8d40`
unchanged. Frozen Wang1.0.10 SHA256
`f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`,
public core8b3b3140, strict10/352/46, Git-only PATH, clean HOME, Git network
disabled after acquisition, child CWANG0/empty PATH, no external archive
or C toolchain. Static Linux amd64 ELF SHA256
`33e4856cba4b04f722d0dfd3049bf8b2bb0f8258aa79930bc1de7994aef96535`,
independent offline maintainer Go peer SHA256
`09dd5eb31dff386afe9ef074dd7fae15b294fb4f2f00852f3079137c1bb745af`.

Actual cached Ubuntu24.04 amd64 target guest on AArch64 Kiri, network-none,
1CPU/256MiB; **20/20** synthetic modes. TLS1.3 exact h2 ALPN, independently
checked HTTPS scheme/authority/path and binary request, unary and fragmented
finite stream/empty/known status, malformed duplicate/missing trailer,
wrong media, reset/GOAWAY/wrong stream, deadline/truncation/message cap,
wrong CA/name/ALPN/no ALPN before application, wrong initial SETTINGS,
invalid endpoint/timeout before dial. No automatic replay or reconnect.
Server-auth only; no real gRPC service, bearer/mTLS, arbitrary streaming,
multiplex, VM/WBC TLS, other targets or physical x64 performance. Own
scratch/container removed.

Current canonical source migration with strict retirement compiler19f2689 CWANG=0: Root strict ownership clean and 27 total local protocol VM cases passed (19 initial, then affected Grpc6 and Resources2 after exact source/fixture correction); old case manifest entry rejected. Optional TLS strict exact fully local graph 8/261/37 ownership clean; ByteCodec lock 94fe4c30a81dac6bc4d8e22e3858f6cc3855a55abf1149d4724d519a9eeb36c3 from exact e5fda831df8bcdfb8f518cdf58fb2223ad042fce. No new native/TLS live peer claim. Historical earlier dependency pins are evidence only; review current exact source and lock.

## Exact canonical installed source receipt

Exact current source b683ff523ecc9e17b8f255c877e67de019bf3a5e and ByteCodec e5fda831df8bcdfb8f518cdf58fb2223ad042fce three-row v3 lock b556a807750cc184278c1e0b695a38699a251d90ab8050c2bd7140271b7b5cac strict retirement19f2689 9/262/37 ownership clean, lock unchanged, Git-only PATH/network denied after acquisition. No new live TLS/native claim.
