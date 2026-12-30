# wang-grpc

[English](README.md) | 简体中文

Wang 的 gRPC 线协议辅助库，依赖 `wang-bytes`。

## 能力
- 帧格式 `[compressed:1][length:4 BE][payload]`
- `EncodeFrame` / `DecodeFrame` / `EncodeStream` / `DecodeStream`
- `MethodPath`，17 个状态码：`StatusName` / `StatusCode`、`IsRetryable`、`HttpStatusForGrpc`
- HTTP/2（RFC 7540）：`Http2EncodeFrame` / `Http2DecodeFrame` / `Http2DecodeStream`、SETTINGS（`Http2SettingsFrame`、`Http2ParseSettings`）、PING、WINDOW_UPDATE、RST_STREAM、GOAWAY、客户端 preface 与帧类型名
- HPACK（RFC 7541）：完整 61 项静态表、RFC Huffman 编解码、整数/字符串编码、indexed/literal/incremental indexing/never indexed、动态表大小更新与淘汰
- gRPC-over-HTTP/2：`GrpcRequestHeaders`、`GrpcResponseHeaders`、`GrpcTrailerHeaders`、`Http2GrpcRequestHeadersFrame`、`Http2GrpcMessageFrame`、`HpackEncode` / `HpackDecode`

## 测试
```bash
wang test tests/Grpc.test.wang
wang test --native tests/Grpc.test.wang
```

## 资源

- `src/resources/manifest.json`；`src/Resources.wang`：`ManifestJson`、`ValidateManifest`、`ValidateFrames(text)`
- `tests/resources/frames.hex`：帧测试资源，通过 `io.read_all` 加载；`tests/Resources.test.wang` 校验清单与帧
- 辅助：`ContentType()`、`TimeoutHeader(ms)`

边界：已实现协议级帧/HPACK 编解码、线协议辅助和有界 h2c TCP 一元传输；TLS、多路复用及完整 HTTP/2 实现不属于本库范围。

## 有界 h2c 一元结果契约

`H2cUnaryCall` 仅在 HTTP 200、明确终结 `grpc-status: 0`、END_STREAM、
恰好一个完整未压缩消息时返回 `Ok = true`。兼容旧接口，`MessageHex` 保存完整
五字节头及正文。远端非零状态返回 `Ok = false`、`Error = "grpc_error"`、
原始状态码（0–16）和 grpc-message。缺失或非法状态使用 -1；畸形结果不会假装成功。
`Transport.ValidateUnaryResponse` 提供无需 socket 的确定性结果校验。

接收 HTTP/2 帧受本地上限约束，发送 DATA 受对端帧长/窗口约束，响应帧总长
限制为 65,535 字节。接收 DATA 统计连接和流窗口并发送 WINDOW_UPDATE。
不支持的 continuation、padding、priority 和 server push 明确拒绝。
仍为顺序 h2c 一元客户端，不宣称 TLS、压缩、流式调用、deadline、
跨头部块 HPACK 状态或完整 metadata/content-type 校验。Net I/O 错误可能 trap，
调用者需负责超时策略。

Wang 1.0.9（macOS arm64）VM 及 Native 各 13/13（原有 8 + 新增 5），
包含合法及缺失终结状态的本地环回测试。

## 当前编译器及所有权迁移

179 条历史声明迁移为 const；bytes 固定公开 main 提交
44e15f7b388dbb69010033fe22d0ef0464b548de，并跟踪 v2 锁。移除旧 wang-json，
资源清单直接使用有界 JSONWire（64 KiB、深度 16、4096 token、每对象 256 键，
拒绝解码重复键），精确顶层字段，不混用 JSON 路径或数字转字符串版本号。
HPACK 动态表自有增删，整数读取返回值及位置，连接流控与传输缓冲由所有者修改，
模块级调用形式不变。当前 macOS 严格包及三个调用者检查通过，VM/Native
各 13 项（HPACK 向量、流控、畸形帧、本机 h2c 合成响应与缺失尾部）。
未连接真实 gRPC 服务，未验证 TLS、完整 HTTP/2、流式调用、Linux 或生产。

### 流控边界和 SETTINGS

窗口运算先扩展到 int64，再校验 int32 有符号边界；未知/已关闭流、窗口溢出及
拒绝接收不修改流控状态。初始窗口变化先校验所有活动流（可合法为负），再提交。
服务端 SETTINGS 验证完整载荷、stream 0、ACK 空载荷、支持值及重复中间值，
拒绝服务端 ENABLE_PUSH 和非法窗口/帧大小；全部通过才发布最终支持值。
非法握手设置关闭且不 ACK，调用中非法设置中止。未知设置 ID 忽略，仍是有界
一元 h2c 子集。流 ID 在 31 位上限停止，新流独立默认接收窗口。
新增 VM/Native 各 4 项及受影响旧流控/h2c 各 3 项通过，严格包及调用者通过，
包含实际本机非法 SETTINGS 无 ACK、合法 ACK 夹具；未验证真实服务、TLS、
完整 HTTP/2 或跨平台。

### 有界 HPACK 解码

HpackDecode 先线性验证 ASCII hex，再解析自有字节窗口；每块构造一次解码 trie，
避免逐 bit 全表查找。前缀整数拒绝截断、溢出及过长续字节；字符串使用明确结果，
无保留哨兵字符串。HpackHuffmanDecodeChecked(hex,maxOutputBytes) 提供明确
成功/错误，拒绝 EOS、非法末尾填充、输出超限和无效 UTF-8。旧字符串解码失败
返回空值，不可作为验证接口。
编码块 64 KiB、解码头列表 64 KiB（含每字段 32 字节）、256 字段、动态表
4096 字节，最多两次字段前按序大小更新；动态索引、字段名/控制字符、UTF-8
非法时不发布部分头。仍是保守 UTF-8 HTTP/2 子集，动态表仅块内，无跨块压缩保证。
新增 VM/Native 各 4 项（VM 分阶段），旧 RFC 向量和本机 h2c 受影响回归各 5 项。
实际本机无效 HPACK 关闭且无部分响应。严格包及调用者检查通过；未验证真实服务、
TLS、流式或完整 HTTP/2。

## 严格头部与有界有限服务端流收集

`H2cUnaryCall` 与 `H2cServerStreamCollect(client,path,authority,payloadHex,maxMessages,maxMessageBytes,maxEnvelopeBytes)` 共用一个顺序 prior-knowledge h2c 状态机。首个头块必须先有唯一合法 :status 与 gRPC content-type（application/grpc 或 +ASCII token，无参数），可选 grpc-encoding 只允许 identity；终端必须 END_STREAM 且唯一 grpc-status 0–16，不允许伪头、重复状态、终端 Content-Type。Trailer-only 远端错误可识别；拒绝错误阶段、不同 stream DATA、无状态结束。请求目标/authority 先进行可见 ASCII 与长度/hex 检查，拒绝非法参数时不发送请求。合法一元调用继续保留完整 MessageHex 与 65,535 字节信封上限。

新接口返回有序独立 `List<bytes>`，允许零或多条完整未压缩消息，调用方上限 1–128 条、单条 0–256KiB、总 gRPC 信封 5 字节–1MiB，另有 HTTP/2 控制/帧开销 128KiB、4096 帧及原 1–60000ms 整次截止时间。任意 DATA/信封分片、空值、NUL/非 UTF8 bytes 可精确保留；只在完整 HTTP200/grpc-status0 才发布消息。非零终端为已知错误、消息空；截断/超限/非法/发送后失败 UnknownOutcome=true、关闭且不返回部分消息，不自动重放。

这不是实时逐条流式回调、双向/客户端流、多路并发、完整 HTTP/2、跨块 HPACK 或 TLS。冻结 Wang 1.0.10 Mac arm64 SHA256 b0f1664c7dc80e63d75d9bc056843f7ec85a7c25c75868f59c0381fcb2a8baed：严格包和调用者、新纯测试 VM/native 各2/2、旧受影响各5+3+1、独立 Python 真实本地 TCP HTTP/2 对端17模式 VM/native 各通过。使用 WANG_GATE_COMPILER=wang python3 -B integration/RunServerStreamPeer.py。未连接真实 gRPC 服务或跨平台/吞吐量验收。

新精确公共同锁冷安装：`integration/RunInstalledStreamPeer.sh`，grpc633e4e0 + bytes44e15f7 v3 锁，禁用 Git 后普通项目严格检查、嵌套安装测试列表和 VM/native 各1/1；独立 TCP 完整/空/错误流 VM/native 各3/3，通过且锁未变化。不是远程真实服务器/TLS 验收。

`TrustedH2WireFactory.Open` 在绝对截止时间内返回全新独立所有权 wire；帧引擎仅借用工厂而不保留，`NewH2OnTrustedWire` 仅公开操作式连接、私有帧引擎和固定 HTTPS scheme/authority、独立读取缓冲。该调用者自带 wire 边界不证明 TLS 或身份，不允许把它说成 verified。原明确 h2c 本地 API 保留，复用原 unary/有限流/流控/终止 trailer；未知关闭、不重放。单 owner 同步截止时间，非并发取消。新定向纯1/1及直接相邻10/10各 VM/native stock0。真实 verified TLS 为独立子包。

可选 [verified HTTPS 子包](https/README.md) 编译器内置 TLS1.3 精确 h2 ALPN、独立证书名/数字连接端点/DER 信任、私有固定 authority 帧引擎。原 h2c 独立，禁止降级重放，不宣称 bearer/mTLS/完整 gRPC；源码预检及官方 stock0 冷安装实际独立 TLS/H2 原生20/20通过，v3 三行锁不变，Git-only PATH/获取后禁 Git 网络/子进程空 PATH，AArch64 Kiri 的 amd64 guest，无真实服务、外部 archive/工具链、WBC TLS 或其他平台/物理 x64 性能验收。

## Canonical source / 规范源码

Current primary Mac retirement compiler19f2689062bb CWANG=0. Root strict ownership clean and 27 total local protocol VM cases passed (19 initial, then affected Grpc6 and Resources2 after exact source/fixture correction); old case manifest entry rejected. Optional TLS strict exact fully local graph 8/261/37 ownership clean; ByteCodec lock 94fe4c30a81dac6bc4d8e22e3858f6cc3855a55abf1149d4724d519a9eeb36c3 from exact e5fda831df8bcdfb8f518cdf58fb2223ad042fce. No new native/TLS live peer claim. Use Grpc, ByteCodec, GrpcTls and exact `src/Lib.wang`; historical live/native receipts retain their original source/pins.
