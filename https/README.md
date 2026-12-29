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
private engine rejection. Actual exact cold installed native gate pending.

`scripts/RunNativeGate.sh` requires reviewed compiler and exact public child
commit; defaults stock0, refuses external archives, independent reviewed
prebuilt peer or explicit offline Go maintainer peer. No live provider,
cluster or user credentials. Go/OpenSSL/Docker only independent test tools,
not application dependencies.
