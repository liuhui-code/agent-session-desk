# 2026-12-13 原生程序状态链路

范围见 [ADR-0103](../../adr/0103-native-program-observation.md)。本轮有界目标已完成：最终固定runtime／原生信号／v2／UI链路、Windows真实Codex、桌面状态与重开验收均通过，完整demo已旁置交付。本报告随实际结果更新；不将协议／模型代替 Windows 原生、真实 Agent 或桌面点击。

## 已实现

原 native parser 直接产生 print／C0 输出计数、独立 BEL、OSC133 命令边界、OSC9;4 进度和 OSC7501 程序状态。九个有限标量经协商的 `program-observation-v1` 进入完整帧和 delta；复制冻结不冻结 live 状态。后台只读同原 pane 的格式，不 attach、不读正文、不写终端；单 worker／每轮至多2个目标／2秒总期限。工作、等待、恢复和空闲来源明确；旧 runtime 无能力及过期观察保持 unknown。

UI 原生报告覆盖画面摘要。已有可信逐请求事件仍优先；新 `TerminalReported` 为临时聚合状态提醒，不是持久批准事项，也不给队列投递授权。查看／稍后不解决 blocked/error；BEL查看只确认该次观察。重复 blocked 保持 occurrence 和提醒身份；Run更换、退出和显式删除清除原归属，迟到回执不能接管。前台健康受监督连接保留已确认的静默工作；后台鲜度15秒，进度15秒无新报告即未知。

## TDD 与本地证据

[证据目录](2026-12-13-program-observation-evidence/)保存关键失败及复验，原始可选原生测试条件保留。

- `wire-red.log`：新字段被旧 view 白名单拒绝；`wire-validation.log`：完整九字段、缺字段、非法枚举／kind／计数关系、缺能力及 state-only delta 所有权通过。
- `ui-red.log`：显式 working 没有达到原 UI 状态；定向复验覆盖 working、不被另一 task 的 working 覆盖的 blocked、重复去重、查看／稍后、恢复、过期不导航及旧 Run。
- `backend-liveness-red.log`：观察后 pane 已移除仍被接受。增加独立原 pane liveness 重验，`backend-contract-green.log` 通过；同组还覆盖错 pane、dead、截断、超长、非法语义、旧 Run 和变更 launch。
- `deletion-red2.log` → `deletion-green.log`：显式删除释放新缓存及保留有界容量。没有把 discovery 暂时缺失当作删除。
- `bell-red.log` → `bell-green.log`：查看 BEL 不留下永久待处理，后续新 BEL仍提醒，blocked仍 pending。
- `parser-unit.log`：独立 std Observer 7项通过。`parser-final-integration.log`：最终真实 vt100 crate 的3项集成通过，同屏重复输出、分段OSC/BEL终止、复制冻结仍见live状态。
- `parser-final.log`：完整 lib 单元集被旧发布源码遗漏 `tests-rs/test_issue673_scrollback_cow.rs` 阻断，未通过；没有删除该上游测试声明或以3项集成冒充完整单元集。随后从摘要固定的官方归档 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`恢复缺失 tests-rs到全新副本，343份原文件不变；完整parser单元75项及集成3项均通过（`parser-complete.log`／`restored-parser-tests.json`），没有覆盖生产代码或既存ASD测试。

完整Go按源码阶段分轮执行，第一轮普通 2992通过／243跳过、race2994通过／243跳过，均0失败；其中新增测试时间不同，计数不叠加。vet、module和两个旧 profile通过；catalog 初次因 ADR新增后派生 COVERAGE过期失败，已从JSON重新生成。桌面poll修正前一轮普通与race均3007通过／243条件跳过、1284顶层通过／186顶层跳过，0失败；vet、module、两个profile、source-limit及catalog均通过；固定新runtime后的该轮同样全部通过（`go-runtime-final-checks.json`），命令／计数见 `go-final-checks.json`。前一轮不能归给后来边界修正，重复执行不叠加。

## 固定源码与原生构建

基线为已交付源码 ZIP `7c716f46108788505260c7517e30bc9565f538d6a26b1004771d76ab63eb5002`；新增18个改变的路径、343份最终文件摘要见 `final-source-manifest.json`。Cargo.lock未变。旧ZIP缺失Windows必需图标，按官方固定commit `20aa1d7254ee93f64dafa059ef89341d9767470a`恢复，SHA256 `35919d08aa07023622e362ff86acc75eae88346c1d3e3b41fc61298ad7a6530c`；两个inline module路径空目录同时恢复。详见[重现说明](../../../tools/experiments/psmux-program-observation/README.md)。

首次 Windows offline build 因缓存缺 chrono 失败；按原锁 vendor247份依赖，vendor ZIP SHA256 `841d1c40d70fcd9fe95052032652bdf3a3ea4615253a3c8c60652850d82cd699`。第二次构建暴露旧源码ZIP缺图标（`rust-build2.stderr`）；补齐资源后第三次原生 release 构建成功（07:27:56Z→07:48:08Z），新psmux SHA256 `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`；原SDK两份指纹未变。Windows实际343份源文件与最终清单全匹配。没有升级依赖、放宽hash或修改用户工具链配置。初始Rust `NAMES`数组长度失配和集成测试未注册失败也保留在本地原始日志；修正后实际编译及3项parser测试通过。

## Windows 与真实 Agent

旧6ca runtime上的原生 RED 已执行：终端仍连接，fixture已发working，但Screen.Program.Available=false，UI为unknown，测试按预期失败。新runtime使用系统ConPTY的首轮仍收不到OSC7501，Available=true但Revision=0，失败保留。换用产品原有固定SDK完整bundle，18.74秒原生GREEN通过：同屏输出、静默16秒working、blocked优先、重复身份、背景只读格式、恢复／idle／prompt及原Session/Run/PID保持。没有把系统ConPTY失败归为通过。

真实 Codex 固定0.173.0／commit `fcff6f6317b59220fa4a928b10c8f75cc706960d`，仅安装在隔离测试目录；官方归档SHA256 `cab5be1737a9a030b0455953ba36a1fd779fed9869d726a32f2a9d3247d65540`，exe SHA256 `ca2ad541683b3743e62bc3fb8b4d226bb4b88b555314e902a9851b45dd5fcaf7`。本轮测试使用隔离CODEX_HOME、禁止历史和更新检查、本地受控Responses接口，无真实模型服务、用户hooks或用户Agent配置读取。第二轮4.28秒通过working→真实question blocked→测试显式Enter→done/idle，原问题回答回执在显式Enter前为0、之后为1；全过程3次接口请求。首次已达到working和blocked，但驱动错误地要求接口总请求数必须为1，故失败；改为核对原call_id回答回执，不把辅助请求等同于代答。原失败与复验日志均保留。首轮驱动还复用了native-green-result文件名，结果文件被覆盖，不能拿该JSON证明原系统ConPTY时间或新Codex通过；各自独立日志保留，后续轮次改为独立路径。

Windows UI首轮缺外部JSON夹具，8项顶层／20含子项失败；两项新增原生测试仍通过。补齐13份公开夹具及准确工作目录后，全套539顶层／1445含子项通过，12项条件跳过，0失败；数量见 `windows-ui-counts.json`，不将首轮抹除或叠加通过次数。

桌面另用两个隔离普通PowerShell和真实鼠标点击，检查背景waiting、静默working、恢复、idle和重开。首轮脚本无clipboard API且实际窗口正常退出0、两原fixture经owned stop清理，但初始两idle断言失败、0点击：窄侧栏实际只显示单行图标，原脚本误要求第二行文字；同时画面确实暴露后台始终unknown。`poll-order-red.log`复现同一poll的refresh先设置pending，后台观察一直被拒；先固定采样资格再enqueue refresh后GREEN。轮询修正后的Windows UI540顶层／1446含子项通过、12条件跳过、0失败，真实PowerShell和真实Codex再次通过；普通Go3008通过／243跳过，最终普通与race均3008通过／243条件跳过、1285顶层通过／186顶层跳过，vet/module/两个profile/source/catalog全通过（`go-desktop-final-checks.json`）；新干净包见下，不能把9eacd78a桌面失败归给最终修正或称其通过。用户既有runtime和Run不覆盖、不停止。新runtime需完整旁置包并验证后交付，程序单独更新不得跨runtime契约。

## 范围限制

此为所列公开信号子集，没有OSC7501能力查询回复。普通不发信号的CLI无法获得精确Agent状态；进程／shell存活不是Agent工作证明。8-task聚合提醒没有逐请求完整生命周期；后台有界轮转不承诺无限会话实时性。长期资源、所有Agent、完整鼠标／IME和发行接受仍独立。

CodexSaver最初一次只读代码定位返回view解码／应用／测试入口，经本地核对；早期测试草稿委派被路由回Codex。用户更新协作规则后另并发委派生命周期和原生测试脚本两项只读复核，均在MCP120秒超时，没有返回可用报告、模型名或patch，未盲目重试。最终审查和验证由Codex接手，不将委派失败当作外部复核通过。

## 最终桌面与交付

最终产品提交为 `afefe4c39074591b6d416d47973c6372e2cf938d`，三份Windows程序均为普通构建、`vcs.modified=false`、无实验tag。新psmux仍为上述`1b9758…`，SDK指纹未变。完整包118份负载逐项核验、doctor退出0；ZIP SHA256 `70c706eeccec251e3937cf6febb5aed5cba4fc8748fae83ff43f5ed71d2ea62f`，源ZIP `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d`，程序SHA256 `b90f390bdeb9bfe20c2775cefaca75955de74560e65604eefcda09944616c40f`。与前一9eacd包分开保存，详见`builds2.json`和三份final-buildinfo。

第二轮afefe真实桌面完成working／后台waiting／16秒静默／原生双击切换／重复等待／恢复／idle和第一次退出0，但重开首帧尚未绘制就抛No divider，整轮仍failed（`desktop-second-result.json`）。只修驱动：未观察到divider时等待，不放宽点击前景／归属守卫，不更改产品。第三轮同一完整包在全新目录复验通过，42回执、4次真实点击、5张完整截图；两原fixture PID/FILETIME保持，关闭UI后仍存活，重开仍idle；两次UI正常退出0，最后fixture phase18自然退出0，再owned stop清理backend。`desktop-final-result.json`保留完整顺序、原Session/Run和独立进程身份；没有强行结束用户进程。所有本轮桌面驱动均没有clipboard API。

![原生点击后的等待与另一会话工作](2026-12-13-program-observation-evidence/desktop3-waiting.png)
![重开原会话仍为空闲](2026-12-13-program-observation-evidence/desktop3-reopened.png)

另用最终runtime执行原生选择／复制／粘贴回归，1项通过：鼠标释放不自动复制，三次Ctrl+C均保留原生高亮，Ctrl+V恢复光标且显式Enter只执行一次；只用内部clipboard替身，不读取系统剪贴板（`selection-regression.log`）。这项单独执行，不把它叠加成另一轮完整UI数量。

用户可直接双击Windows桌面 **Agent Session Desk v2 Status Test**；目录为 `%USERPROFILE%\asd-v2-status-20261213`。固定launcher的version实际解析为 `Agent Session Desk 0.1.0-alpha.6 afefe4c`。未替换原“Agent Session Desk v2 Test”入口，旧alpha SHA256仍为 `4d314908c7d4d716db1e5c238f9d76c6d82325454d93855fb99cf2d1b65b2cd4`，交付前后3/3旧runtime PID/FILETIME/路径一致，旧data读写均0。新包未启动用户工作台，不拷贝测试会话或Codex测试配置到新demo；首次打开为空工作区。这是跨runtime的完整旁置包，不能把旧进程说成支持新字段或绕过更新器仅exe跨契约限制。

最后14个明确拥有的测试任务均移除，私有测试根下活动程序为0，旧3个runtime仍保留；`final-cleanup.json`只记录审计和任务结果，不用Task Scheduler的0代替实际测试结果。交付回执见`demo-delivery.json`，源／构建／失败／复验及脚本按`index.json`摘要归档。新包说明与剩余范围一致；没有对所有CLI、所有系统ConPTY或长期资源作接受声明。

提交链：`69720756`实现与ADR，`9eacd78a`固定已原生验证的runtime，`afefe4c3`修复真实桌面发现的后台轮询饥饿；本报告最终证据提交不改变交付程序。
