# ADR-0097：有序复制状态与原生共享模式

2026-12-05；父提交`7073ee7`，初始工作树干净。继续全阶段目标，不把本切片改成完整B／C／D。保留现有updater、删除会话、viewport及其他既有提交；仅源码和隔离本地执行，不连接Windows、不操作用户会话／安装／剪贴板，不推送发布。

## 实现与边界

按[ADR-0097第4.18节](../../adr/0097-bounded-terminal-transport-and-independent-health.md#418-有序复制状态操作及副作用边界)及[集中协议](../../TERMINAL_TRANSPORT_COPY.md)，新增独立`copy-state-v1`，严格依赖input-receipt。内部能力位改16位，线上规范字符串／24B记录头不变；未知位仍拒绝，255现在是包含全部8项已定义名字的集合，511仍非法。旧已发布legacy／compact不使用该协商；不能把旧实验v2遇未知feature拒绝说成已发布兼容通过。

12类复制状态操作复用原kind=2、seq／credit／固定owner和同连接native完成屏障，直接委托原copy引擎。copy原语不解释按键、CLI或shell，不执行yank／copy-pipe。原Main设置dirty使legacy视图可观察变化，实际进出copy继续原mode-change hook；配置hook的其他动作不冒充已经完成。search文字按原UTF8／64KiB输入上限预付并以base64原样传递，日志／Format不含查询正文。

结果为copy_state_result／CommandApplied，携带有效尺寸、copy_mode与实际offset；与输入字节written及viewport_result互不替代。所有状态操作共用Mutation屏障，结果＋累计信用＋原Write结束后取得一次强制新epoch checkpoint，应用＋ACK后恢复。安全mode拒绝也重建，未开始取消恢复旧基线，已开始不确定不重放。没有新增per-action goroutine、线程或独立writer。

copy-state scroll只浏览copy历史；通用pane wheel、程序鼠标／release、copy键绑定／prompt及yank可靠host链仍须完成，不能用这12个原语替代它们。PSMuxV2View仍不是完整产品Connection，默认入口继续关闭。

## RED／GREEN与故障取证

- Go encoder／API首次因不存在而编译RED，新增后通过。feature先有uint8无法表达256的编译RED，改成运行时转换后再得到缺copy能力／依赖的行为RED；扩宽内部位集并加白名单后GREEN，没有放松线上未知字段规则。
- Rust原schema以input/schema拒绝合法copy enter而RED；新解析器GREEN，并验证12动作、空payload、Unicode字面查询、边界／null／缺参数／跨操作字段／坏UTF8及禁止yank／命令字符串。
- 同一1500ms原native write夹具做明确负控：**只在测试副本豁免copy前序屏障**，独立pane_in_mode已经为1，而原write／flush完成文件尚不存在，探针RED。完整同源屏障版本GREEN，control可前进；接收回执的先后不能代替实际状态修改顺序。负控不是已发布版本的现场复现，也不改正常源码。
- 排队取消回归分别覆盖copy／resize：原输入Write尚未返回时取消后继操作，不写出、不消耗input_seq，恢复同一旧基线；原输入与随后普通文本仍各一次。排空观察者取消不取消原操作。
- 混合测试首次有uint64/int的夹具编译错误，修正后又在set-buffer失败。阶段化检查确认未指定-t而访问了隔离namespace__default；明确指定自有Session后GREEN，不改产品或跳过用例。所有失败保留，未归因为复制引擎或Windows。

- 首次完整Go检查为2873 pass／2 skip／1 fail（207.595s），失败仅为新增handshake往返夹具：选择范围扩至95／159／223／255，offer仍硬编码63。产品NewBinding正确拒绝越界子集；只修正测试offer并保持拒绝规则。冻结前后唯一变化文件是handshake_interop_test.go，产品／Rust源不变；保留首轮日志及原始夹具哈希，重新执行全部门禁，不单纯重试原失败。

## 本地实际执行

环境为macOS 26.6.2（25G83）、Go1.27.4 darwin/amd64、Rust1.95.0；源归档继续固定SHA256`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock不变。所有新native角色从同一冻结源码构建，selector只在原AUTH成功后的测试副本注册；真实服务、复制引擎和VT不替换。

真实Unix原pane验证：enter／exit、相对move、anchor／clear／rectangle／select-line、scroll／page、search／next／previous共12类动作；新checkpoint保留原Scope、选区／搜索metadata和实际offset。Unicode／组合字搜索与OSC8目标保留；500×200冻结copy中resize、重新搜索、退出后向原shell输入，PID变量保持。URI仅是公开测试文本，不访问目标文件；不是密集样式性能或Windows证据。

混合客户端是**真实legacy线格式的Go客户端，不是旧发布exe或Windows Terminal GUI**。没有主动Refresh时也观察到新copy进入／滚动；旧端Escape后，新端move安全拒绝并重建原pane基线，随后原shell可输入。set-buffer未用-w，仅操作隔离backend的paste buffer，纯copy-state操作后值保持；未读取系统剪贴板，不据此声称Win32剪贴板已验收。

真实后端另外验证未选择copy能力、旧epoch及copy-only连接半消息夹checkpoint拒绝；ping正常，原shell保留且未进入copy。合成peer验证早到applied／credit不释放原Write、EOF丢信用保留已知applied、不自动重发、received／input_written／viewport结果不能冒充copy、未选择能力不冻结普通输入。Go与Rust固定schema及真实peer分别验证，不把两个mock互证当运行时证据。

Rust独立合同56项通过，采用既有`--test-threads=1`，因为其中的分配计数与容量池是进程全局量；没有用串行合同替代Go race／服务并发。固定上游缺tests-rs的已知完整Cargo test限制仍沿上一轮记录，本轮不伪称跑完上游全套。

## 全量复验与产物

修正握手夹具后从同一产品源码重新执行全部门禁：`go test -count=1 -json ./...`为2874 pass／2 skip，189.303s；`go test -count=1 -race -json ./...`为2874 pass／2 skip，209.088s；`go vet ./...`和`go mod verify`通过。两项skip为Windows专属Command/PATHEXT用例，不算Windows执行。23个测试package通过、4个无测试package另列，不将package与子测试数量混加。Rust合同56项、原dispatcher合同4项及原poll顺序合同2项分别通过。

最终检查前后857份Go／模块输入摘要逐一相同，含仓库已有历史参考输入，不代表857份产品文件或用例。86个自有Rust模块／累计patch与当前仓库一致；16套隔离源码中清单文件逐一相符，16个native构建产物及最终25项fixture变量的实际文件均记录大小／SHA256。负控copy-bypass仅用于RED，不进入最终全量环境。精确本任务可执行路径审计匹配0项；不据此声称完成所有shell或全系统孤儿进程普查。

Windows交叉产物均未执行：

| 产物 | 字节 | SHA256 |
| --- | ---: | --- |
| asd.exe | 27,102,720 | `9ba924e6c79c762532efdd023d6d06f4f134f6f3c19be3264ee6f7c981caafbd` |
| terminal-windows.test.exe | 8,325,632 | `cdeb0bfe503447c584104925b98c3fe9b6d37a8c1e637f08a11c5a8015403faf` |
| ui-windows.test.exe | 26,936,320 | `f80faefd3a1606ce0671e0bbdff454a75bad0feba43d357ce59022a6bb65bfc7` |
| psmux-windows.exe | 9,816,064 | `e5cf4faa39a0e5752e0bd4d1199b6fd957e803efca2ea0e54b133ca2e1a99b7e` |

[证据目录](2026-12-05-terminal-copy-state-evidence/README.md)保存174份原始项、175份摘要索引产物，合计1,589,000 B（不含README／SHA清单）。包括首次全量失败、原始握手夹具压缩副本、fixture-only变化证明、1500ms负控RED／正常GREEN、源码清单、构建记录和全部最终日志。源／构建摘要不是用户终端数据摘要；测试仅使用公开合成内容。

174份原始项解压摘要及175项存储摘要逐一通过，8份文档1083个相对链接目标存在，自有Rust模块也分别检查≤500物理行。源码500物理行检查、catalog `check --generated`及`git diff --check`通过；339项目录仍designed/not_run（217 ready／122 needs_decision）。本地提交承载当前实现及证据；无推送／发布，生产v2 selector与runtime profile不变。

## 剩余门禁

Main上的copy snapshot／search及parser锁仍可能同步停滞，3s撤权不是底层操作已取消或其他pane公平性证明。native原有history／query／matches及快照成本仍需实际资源测量，不冒充全部进入额外传输池。每操作全checkpoint是B的保守候选，C必须验证合并／行delta和最终手势位置／用户反馈，不能直接作为高频拖选最终方案。

完整copy键位／交互prompt、程序滚轮／鼠标／release、原yank事件与host单次调用、完整Connection／UI本地Session/Run／删除代次、A2整体资源／公平性、C增量及D完整包仍未完成。Windows Terminal、真实Agent、ConPTY完成／取消、宿主滚动条、8小时默认shell闲置及安装／更新／回退均未执行。纯闲置freeze没有现场闭环，未宣称已修；不启用默认v2或改变runtime profile。
