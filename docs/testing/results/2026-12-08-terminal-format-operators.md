# 终端v2：格式中间值与繁忙parser

从本地`2a91e852`继续ADR-0097 §6.10，保留updater、删除、输入及已完成的resize／capture修复。本轮只用隔离的公开fixture与原PTY；不连接Windows、不操作用户会话／安装、不推送发布。普通默认仍关闭。原始日志、角色和复跑命令见[证据索引](2026-12-08-terminal-format-operators-evidence/README.md)。

## 逐项RED／GREEN

1. 03在原实际格式求值器复现：`#{=1:#{s|(a+)|$1…重复128次…|:a…重复4096次…}}`虽然最终裁成1字节，仍先分配524,288B。原最终结果失败并没有阻止这次中间分配。新format_replace对首次match的捕获替换做两遍处理，先计算完整结果含prefix／suffix并准入，再写入有界Text；超额不产生前缀。06及最终定向回归通过。
2. 06复现`#{=-2147483648:abc}`在debug profile的取负overflow panic；这不是Windows发布包发生同一panic的证据。旧release的环绕和分配路径不当作稳定语义。08修复后极值及20,000字符裁剪通过：用unsigned_abs和借用UTF-8边界，不再为很短结果先建完整rune Vec。带marker正／负裁剪仍按原scalar语义。
3. 08在实际AppState／control_dynamic::poll中让原pane parser锁被另一个线程有限持有500ms，Main被阻塞504.324ms。11／18修复后同一夹具要求poll在100ms内返回，通过后仍等待原500ms线程结束，不能把整项0.5s测试时长写成Main延迟。16个scoped读取改用try_lock；busy不发布默认零值，不关闭订阅；释放锁后按原due poll送出值。一次性查询测试另验证一个错误、同连接下一命令代次恢复、无重复回复。

这三项不是所有timeout／FREE-LINK、真实Agent或Windows纯闲置的根因证明。尤其后台`#(...sleep 0.7...)`仍沿同步Command::output占住Main：上轮705.597ms实际双pane RED保持，没有用异步缓存、回放原脚本或提高250ms门槛掩盖。

## 语义与资源边界

fixed regex替换的1,805组对照由5种公开正文×19×19种replacement组成，覆盖命名／数字／可选／缺失捕获、最长引用、`${1}a`、`$$`、无闭合braces、Unicode及超大数字引用；另覆盖超额后新Scope恢复。trim覆盖UTF-8／组合字符及i32两端。剩余Regex::new编译工作区、DFA与matcher预算尚未由本节关闭，不能把完整String预检称为全格式资源闭合。

busy是没有获取读取证据；scoped一次性回复走原失败代次／sentinel，仅报`terminal format pane busy`。订阅保留旧值、旧身份及原有每秒轮转，不持久化终端正文，不新增重试执行或native副作用。未进入Scope的旧status路径仍保持原读取合同，完整Main公平性继续待验。

## 固定来源与复跑边界

psmux仍为MIT固定`20aa1d7254ee93f64dafa059ef89341d9767470a`测试源，原发布ZIP及Cargo.lock未变。准备器按完整patch顺序纳入format-operators.patch与独立≤500行模块；最终正式prepared tree与恢复上游测试树分开，手工overlay仅用于中间RED，最终不用这些树构建候选。

本轮借Context7查询公开regex API／replacement合同后，以缓存crate的VCS信息固定regex 1.13.1 commit `2b527599eb9eea0dcc288c704584f242f26a5c61`；依赖锁checksum为`f020237b6c8eed93db2e2cb53c00c60a8e1bc73da7d073199a1180401450218d`。实际regex-automata 0.4.18的VCS是独立commit `e6ad938198e68339a593f85d228f2d44cb54718f`，锁checksum为`ad8553b9b26413251cbf30e620595c7a41b3887f03da04579c0e6b0d6a06b4b2`；35记录实际源码SHA256，没有把两个crate误当同一次发布。参考[公开replacement接口](https://github.com/rust-lang/regex/blob/2b527599eb9eea0dcc288c704584f242f26a5c61/src/regex/string.rs)、[实际interpolation合同](https://github.com/rust-lang/regex/blob/e6ad938198e68339a593f85d228f2d44cb54718f/regex-automata/src/util/interpolate.rs)。依赖原MIT／Apache-2.0许可保持，新模块为ASD独立实现，没有复制该库、iTerm2或tmux代码。

11和16各有一次错误过滤器运行0项，驱动返回125，明确不是通过。17列出实际注册名称后18修正过滤器；已有native小字节突发测试位于native_payload::contract_tests，不是假设的native_byte_batch::模块。01首次build误指目录，未开始Rust构建；04／05曾重叠等待同artifact锁，最终源码与构建完全重建并独立记录，不能用中间角色签收。

## 最终验证与固定材料

18实际50项定向执行通过（与完整运行有重叠，不相加）。19／26完整原Rust为4,838通过、96失败、1 ignored；相对前轮4,830／96／1，失败名称集合完全相同，新增8项回归通过。原92失败和四项超预算paste兼容差异都保留，没有过滤、缩量、提高额度或将全套写成绿。

23最终Go普通／race各2,939通过、205skip，vet／module verify／500物理行、339设计catalog结构及10项准备器测试通过。15未提权运行遇loopback bind被sandbox拒绝，后续23在允许本地socket的环境实际执行成功；不是跳过这条回归。自有Rust最大475行。catalog不算产品执行。

20正式普通／显式candidate源码均268成员，manifest SHA256分别为`bd45c8f6996724375e00cf6219f3bed19cdd41a3c031e6ad40a765ebb53fdc1c`／`818561f27e2e2ac9e43a3f1feb6f14c5c1f44f60b9b0cf60a06a611b35618a7e`。无钩子native release为7,251,136B／`d4e3874afbfa3d1f906e13b4a3cb312e814996863add895525cc90be64a215ae`；Windows psmux.exe交叉构建为10,291,200B／`cabb0636b9937fa40aeca3ab32744c8420a079c838db2fc746e254985298471a`。两个DLL摘要保持，仅更新transportv2runtime验收profile pin，普通profile不变。

21实际三文件的backend／updater／CLI race合同251通过、2skip；25 ordinary profile仍拒绝candidate。隔离program-only升级／回退使用实际PE／DLL字节、受控Probe／metadata／offline，不替代Windows native更新。本轮未改SQLite／TOML schema；跨runtime摘要的program-only拒绝仍保持。24完整Windows Rust Main测试目标交叉编译成功，未执行。

22三轮实际AUTH／CONTROL→Main→完整回复通过：超精度／隐藏捕获膨胀均拒绝，极值裁剪、合法旧sentinel文字和后继查询正常；另一路v2保留scope，使用计算标记确认原shell PID后继续输入。不是物理按键或Agent。30在显式profile以实际新runtime跑candidate和OpenTerminal各三轮，通过；仅强制Unix fixture的adapter与endpoint拼写，不是Windows或ordinary无标签默认已启用。

27–29在全部构建／功能检查结束后复用原20资源子场景，保持5轮、同窗口／样式／预算。500×200两run／行、1／5会话共10,000输入，native回执p99=349–406µs、max=382–635µs；同pane真实TCP停读另5,000输入，p99=281–505µs、max=399–1,305µs。five-normal-120x32启动RSS增量3,223,552–3,354,624B，加入一个100色run／行500×200后14,131,200–14,495,744B，低于原8MiB／16MiB门槛。关闭Go quote均0；保留shell／history的OS RSS仍高13,918,208–14,311,424B，不填0或声称即时返还基线。这些不涉及本轮busy锁注入，不能把数值变化归因于格式修复，也不是TUI／Windows working set或宿主右侧滚动条验收。

## 干净代码提交与本地材料

代码／ADR／首批证据提交为`5a7bd5b3b81c334ff8e3c3ff87f393fef5a1ad2a`，祖先完整保留。33从该准确干净提交交叉构建ordinary／transportv2runtime两profile的asd、asd-launch、asd-fixture、asd-pet八份Windows程序，逐份核对revision及`vcs.modified=false`。

34将八程序、三文件candidate runtime、268成员逐项校验的source ZIP／manifest及原MIT许可保存在本地`build/transport-v2-operators-5a7bd5b3-20261208`，共14项材料；ordinary与candidate分目录，不是已验收portable或原生整包更新。32只读核对8个精确自有映像为0匹配，未读参数／环境或结束其他进程，不作完整子树／Windows清理证明。没有推送、发布或替换用户安装。

## 尚未完成

同步`#()`的完整有界异步结果、其他格式getter／原生调用／CONTROL producer、copy／search与冻结退出的普遍跨pane公平性及超预算上游paste四项差异仍为本地待办。Windows固定runtime整包升级／回退、真实键鼠／IME／剪贴板／Agent、慢宿主／右侧滚动条及8小时原shell闲置恢复未执行。普通构建默认及goal保持未完成；本节不改变ADR验收标准。
