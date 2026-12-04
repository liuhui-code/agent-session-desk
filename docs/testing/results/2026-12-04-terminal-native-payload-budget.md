# ADR-0097：追踪输入的native payload保留预算

基线`4687f09`。上一轮已接真实native epoch，本轮继续A2/B实际输入前置条件，**完整目标仍是A～D**。未完成PERSISTENT v2、input/event/credit/health、行delta、完整runtime或Windows原生门禁；不连接Windows、不操作用户会话／安装，不推送发布。

## 源码事实与实现

固定Alpha6 archive SHA256仍为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，psmux3.4.0。基线prepared `src/pane.rs:67,353,396`用`buf.to_vec()`及mpsc交接，native writer阻塞时上层仍可继续入队；原fence元数据有预算不等于payload有预算。`src/server/mod.rs:4013,4043,4049`的SendText/SendKey/SendPaste路径仍传播`?`，不能直接把旧队列变成会拒绝的队列后宣称原shell安全。本轮不启用该模式，不把这些源码事实当成Windows现场根因。

- [native_payload](../../../tools/experiments/psmux-transport-v2/native_payload.rs)在已有delivery tracking启用时，复制／接管前获得共同32MiB池租约；每native writer最多64个payload owner、256KiB数据capacity，单bytes chunk≤64KiB。Box及实际保留Vec／String容量计费，data先销毁后归还。String移交无克隆，失败返回同一对象；上游解码分配尚不在此合同。
- quota存在原queue共享close-state，旧／新tracking范围共用，含正在阻塞的native调用。票据丢失、范围detach或writer关闭不提前返还；writer关闭仍允许已进入的native调用迟到完成，不能假称取消／重放。
- 原worker继续按FIFO写入／注入。tracked coalesce在复制前支付旧buffer＋替换buffer＋来源同时存活的峰值；容量不足不复制、不换序，保留下一项分开写。没有每输入线程，不增加用户终端正文日志或摘要。
- 本范围发生容量拒绝，记录QueueAdmission并拒绝后续fallback；native consumer释放空间也不会自动重放。同一inner显式开启新范围时可接受新操作，真实native故障仍不被重置。容量拒绝并不取消早先已接管的数据。
- 新控制探针证实旧native首因可被新范围的更晚容量拒绝抢先覆盖。把原worker局部fault缓存移到原writer共享slot；native fault与admission拒绝在同一小锁下发布，锁内不做socket／native I/O。新范围不能把旧PipeWrite改成QueueAdmission。

原closed Arc扩展固定计数和首因状态，没有新常驻tracker或新worker；固定metadata实际占用会增加，须纳入Windows资源测量。新增Box只存在于tracked payload，原无追踪分支／旧表示保留。channel allocator/control节点、上游请求／解码、Win32临时缓冲与全部legacy输入尚未闭合；**不能称整个native mpsc或全产品额外32MiB已经有界**。

额外防御包络不替代协议32 request／256KiB编码额及release保留。正式dispatcher还必须在接管前预留完整操作的native片段、联合保护release/cancel额度、按origin隔离旧handler错误；否则不得开放实际v2输入／基础能力。默认Go入口及runtime profile不切换。

## RED／GREEN

原始日志与抽取的RED源码见[证据](2026-12-04-terminal-native-payload-evidence/README.md)。所有输入均为公开合成字节，只在内存比较；没有实际Windows API执行。

| 合同 | RED | 最终验证 |
| --- | --- | --- |
| queued＋native在途也受预算 | 原实际queue接受第五个64KiB payload，44 pass／1 fail | 第五个在复制前拒绝，pool保留值不增长；已接管四份仍可排空 |
| 容量拒绝不等于自动取消／可重放 | 初轮候选夹具收到早期失败ticket后立即drop原writer，仅第一份完成 | 这是夹具主动关闭queue导致原有丢弃语义，保留47 pass／1 fail；改为等native进展再关闭，未修改产品丢弃规则 |
| scope更替不能返还在途额度 | 增加受控交错验证 | old scope仍占64KiB，新scope只再接管三份；另一writer可独立前进 |
| paste保留原String且拒绝不走备用重发 | 实际queue＋原paste remainder | 三份paste按原序完成；第四份返回原pointer，fallback写失败；最终字节数只含原接管数据／marker |
| 原native错误不被新quota错误覆盖 | 受控injector暂停worker，使旧PipeWrite在新scope被QueueAdmission掩盖，50 pass／1 fail | 共享首因slot后保留PipeWrite，原直接／partial／flush回归仍通过 |
| 关闭／丢ticket不能提前回收native数据 | 实际blocked writer | close后仍保留≥64KiB，放行并结束后pool归零；不把迟到完成变为重新授权 |

最终native harness52项、memory harness70项；两者含重复基础模块，不能相加当独立覆盖。native harness仍含固定portable-pty-psmux的真实Unix shell三次receipt、原PID／非export变量连续及正常退出；不是Windows／Agent输入接收证明。

## 验证、交付与剩余工作

最终150文件prepared source逐字节验证、Cargo.lock未改；本轮无新依赖／feature，已有Crypto feature来自前提交。Go普通／race各2,609 pass、2 Windows skip，23测试包pass（另4包无测试）；vet、go mod verify、Go及psmux Windows交叉构建通过。825个源码／测试／构建输入在复验前后相同；交叉构建不算Windows执行，不创建新bundle/profile。

下一项仍为实际dispatcher及原连接输入错误隔离、whole-operation／release预算、旧native路径与channel全池；随后接通v2可靠事件／credit／独立health、行delta及完整Windows runtime／8h闲置／性能资源门禁。普通Windows Terminal无Agent闲置与Agent退出两条现场根因都未在本轮闭环，不宣称timeout／freeze已修复。


本机ABI独立测量（只编译复制到临时目录的旧／新实际queue声明，原产品源不改）：QueuedPaneWriter 48→64B，PaneInput 40→40B，shared close data 1→40B，usize=8。按现有Arc两计数头与布局对齐，native heap固定metadata约增加48B／writer（不是新增进程／线程）；这是本机类型布局，不是Windows RSS。未追踪路径不新增payload Box，追踪Box容量随owner计费。原NoView归零检查仍通过，只证明相应capacity owner释放，不证明整个Run成本为零。

| 隔离构建产物 | B | SHA256 |
| --- | ---: | --- |
| native psmux | 23,543,048 | `f19d16464ebd0d0c39fe825e86ecb15a933d032c3cb0bce28750f2bec3d00e50` |
| Windows psmux | 9,669,120 | `cdb8e5f356d170d827ee15ea607731a3ad9c435a0598cb768a9e1e1c19558a63` |
| Windows Go ASD | 27,094,528 | `1d7fad2bd0fe7725742280fd85a413c6f0350d976831c34ec34fac286dca44e0` |

复用构建target前保存上一native／Windows executable及摘要，未覆盖用户runtime。Native／MSVC构建使用同一150文件manifest，本轮只加Rust标准库逻辑，无依赖版本变化。TC-SEND-015补容量、fallback与跨范围首因的设计步骤，原ID／M3／designed/not_run保持；339目录并未因此成为已执行Windows验收。

最终静态核对：61份owned Rust文件最大473物理行，产品source limits／catalog／git diff --check通过；9份相关Markdown的1860个相对链接目标存在。39份归档文件大小／SHA256自检一致，日志未发现认证／签名URL模式。catalog保持339设计用例、217 ready／122 needs_decision，工具执行产品／Windows测试0条。
