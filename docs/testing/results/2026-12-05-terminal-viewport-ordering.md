# ADR-0097：有序viewport与原native完成屏障

2026-12-05；父基线`b397699`／产品基线`57e65f1`。继续全阶段目标，使用TDD推进第4.17节的首个状态操作，不缩减A～D完成条件。保留既有updater、删除、输入、紧凑帧和提醒提交；不推送／发布，不连接Windows或操作用户安装／会话。

## 修改与合同

独立`viewport-v1`（bit64，依赖input-receipt，保留line-delta bit32），通过原kind=2及输入序号／信用发送resize。新Go显式factory与API沿原固定reader／writer／supervisor及30个普通输入owner；不新增每操作task、通道或writer。线上字段和恢复顺序见[集中合同](../../TERMINAL_TRANSPORT_VIEWPORT.md)，设计见[ADR-0097第4.17节](../../adr/0097-bounded-terminal-transport-and-independent-health.md#417-viewport操作与重建屏障)。

后端复用原AUTH／Main、client-size策略和原native resize；限定作用域的结构观察记录原调用结果，不重复调用，不格式化OS错误。`viewport_result`表达applied及有效尺寸／实际调用数，区别于input_written；任何已执行后的native错误均按不确定结束原binding，不回滚／重试／杀shell。legacy外部调用仍保留原返回解释。

接管resize后旧基线暂停；同连接前序native结果明确后才进入Main，最终结果、信用及原Write结束后才允许一次新checkpoint；强制新epoch并ACK后恢复输入。旧ACK、错配结果、非法schema、未选择能力、陈旧基线拒绝。viewport连接Input组装期间保留ping／事件回执进展，拒绝跨基线checkpoint／订阅。原输入-only实验路径保持原兼容语义。

## RED／GREEN与原始失败

- Go encoder首次因缺少API而编译RED；之后验证原序号、空payload、数值字段、预付容量及释放，普通text／paste不变。能力测试先RED（未识别64及依赖），再GREEN。
- 固定上游完整`cargo test --bin psmux`无法启动，缺`tests-rs/test_pr267_backpressure_proof.rs`。保留失败，未删模块或伪造上游套件通过；改用既有独立Cargo合同harness引用真实固定模块。
- Rust resize schema先以`input/schema`拒绝合法空payload而RED；GREEN保留原text/key/paste并拒绝null／缺字段／混用几何字段／越界及非空payload。
- Go peer先因缺少ResizeViewport而RED，随后验证独立结果／累计信用、有效尺寸非echo、旧ACK拒绝、新checkpoint＋ACK后输入恢复。
- 初版candidate虽使回执按序，native resize仍能越过前序write。第一版900ms探针观察尺寸变化；为排除CLI查询太晚，第二版使用1500ms原write延迟，添加实际flush后的`.done`结构标记。同一条件下再次RED：查询已见191×69，而原write完成标记仍不存在。
- 修复原`Inputs.next_dispatch`：viewport遇到较小seq且native结果未知的owner时不派发。相同1500ms探针GREEN，原生前序及resize约1.630s完成，期间control Probe可响应、原尺寸保持；原shell的PID变量仍匹配。延迟只在隔离fixture中、只作用公开Z字节；原write／flush继续执行，不模拟Windows或Agent读入时序。
- 独立Rust合同首次默认并行运行49 pass／4 fail；这些测试共用进程全局allocator计数及全局容量池，错误包含跨测试计量和资源争用。保留日志，按既有串行合同命令`--test-threads=1`复验53 pass。并发服务正确性仍由真实端点／Go race等另验，串行合同不能替它签收。
- 独立handshake夹具首次准备误将非生产注册的`transport_handshake_tests.rs`从生产源树读取，后续Cargo因此无target；修正测试文件来源映射后重新构建，真实Rust capability探针接受95／127，拒绝缺input-receipt的viewport集合。该失败属于夹具准备，不改产品或降低协议拒绝规则。

## 本地证据范围

macOS 26.6.2（25G83）、Go1.27.4 darwin/amd64、Rust1.95.0。源归档继续固定SHA256`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；依赖锁不变，独立模块及累计patch由prepare manifest固定。隔离环境HOME／XDG／registry／目录均属测试，不使用日常配置、clipboard或真实编辑器。

原生Unix路径已验证：191×69实际尺寸与shell `stty size`相符，原PID／变量保留且可继续输入；manual窗口不被191×69请求覆盖，native_calls=0、返回原手动pane尺寸；191×69→500×200→120×32→重复120×32仍保留Unicode／组合字及显式OSC8目标。目标URI仅是公开测试文本，不访问其文件。500×200是此fixture的可表达性验证，不是密集样式性能或资源结论。

实际AUTH／Main还验证旧基线、未选择viewport及半输入期间checkpoint拒绝；同一原shell仍可使用。Go peer分别覆盖早到applied／credit而原Write未返回、排空观察取消、安全拒绝后旧格仍冻结、普通input_written不能冒充applied、错序及native-uncertain撤权。原生调用观察器的错误／嵌套／unwind用惰性结果替身验证，不称作真实Windows OS错误注入。

固定依赖源码另核对`crates/portable-pty-psmux/src/win/conpty.rs:107–140`及`win/psuedocon.rs:432–440`：MasterPty调用Inner.resize，后者通过`?`传播PsuedoCon.resize；实际ResizePseudoConsole返回非S_OK即Err。新观察器因此取得原调用Result，不会只观察parser字段；但它不能证明API阻塞可取消、进程已响应尺寸或宿主显示。源码位置由同一source manifest固定，Windows运行证据仍缺失。

## 完整复验

最终冻结源码上的`go test -count=1 -json ./...`和`go test -count=1 -race -json ./...`均2850 pass／2 skip；耗时分别202.077／200.249s，23包通过、4包无测试。两个skip分别为Windows专用launch环境及PATH/PATHEXT单元检查，不将它们计作Windows执行。`go vet ./...`（2.154s）、`go mod verify`（2.146s）、500行与catalog检查通过；339条设计用例及not_run基线保持。

53项Rust schema／输入／预算合同按单线程通过；原调用结构观察2项、原descriptor选择4项、原poll顺序2项通过，后两项使用惰性布局，不作为native执行证据。真实AUTH／原Main／原PTY的新增及既有回归包含在Go结果中，范围与上节分列，不把合成peer当Windows或Agent。

全部14个原有native角色从最终同一source重建，另有同源1500ms viewport夹具；83个独立Rust模块、15份原／fixture源码树逐文件指纹核对通过。844份Go／module输入在交叉构建及普通／race检查前后相同，其中含历史参考源码，不是844个产品编译单元。legacy及codec／JSON／view的旧对照产物明确保留，各路径和SHA分别列在证据清单中。

Windows交叉构建全部成功，均未执行：

| 产物 | 字节 | SHA256 |
| --- | --- | --- |
| ASD | 27,102,720 | `7d001776301efaece1deaf8945c06bfb629e036ebbc5df799abb2b138f8fa5c7` |
| terminal测试 | 8,271,872 | `924050b0666b031b748950497504dcce02e9959ff6e8bc96525ffdd0890dda77` |
| UI测试 | 26,936,320 | `c53577b571c864af4b42ca8de078358f84990f1cdd1cdc54d14b31bed3738926` |
| psmux release候选 | 9,808,896 | `ec880c4f6a692e4631c3a9dc329133e7fe2125a6a9c5add19bd39f50cd365ccd` |

所有已知任务句柄已结束；准确自有映像路径审计0匹配，不是用户进程或孤儿shell的全局清查。[150份原始材料、指纹与校验索引](2026-12-05-terminal-viewport-evidence/README.md)保留首次失败及最终复验，日志只含测试构造的数据和结构／源码信息，无用户会话采集。Go片段及源码／日志压缩存放，避免在docs中创建额外Go包。本轮本地提交承载全部改动，不改变既有提交，不推送发布。

归档前后核验150份材料的压缩前／后SHA及151项文件摘要通过；九份文档1,108个相对链接目标存在，`git diff --check`通过。仅静态／归档一致性，不新增产品或Windows执行结论。

## 仍未完成

这是B的显式候选，不是完整v2或默认产品入口。原Main同步resize／parser锁的实际取消、阻塞隔离及跨pane公平性仍待验；本轮1500ms停滞的是原输入write，并未证明native resize本身有界。copy／scroll／selection／search／pointer命令、完整Connection／UI身份接入、host副作用、A2整体资源、C行delta及D整包未完成。

Windows交叉构建不等于执行，未进行ConPTY／Windows Terminal、真实Agent、IME、宿主滚动条、8小时默认shell闲置或安装／更新／回退。纯闲置freeze未复现，不宣称本切片解决现场。现有runtime profile不改变，不能仅更新Go exe启用此协议；新旧完整包兼容／回退继续按ADR-0095／0097门禁验证。
