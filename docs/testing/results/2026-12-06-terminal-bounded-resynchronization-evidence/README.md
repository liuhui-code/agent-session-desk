# 有界恢复：原始证据索引

对应[报告](../2026-12-06-terminal-bounded-resynchronization.md)和ADR-0097 §5.5。仅macOS隔离公开夹具、私有loopback／PTY和交叉构建；未连接Windows或用户会话，没有推送／发布／安装更新。

- `01–22`：首条恢复、严格故障、旧／重复帧、失去基线、末帧和父子Write；保留编译及行为RED。
- `23–28`、`35–36`：固定源与原生／Windows构建；24是错误manifest路径，35是共享target缓存误命中，均保留，不计正确私有构建。
- `30`／`32`：初始与修正的1/5会话资源探针；初始RSS缺测和轮换不足不作有效零值；32才用于报告。
- `31`／`soak-summary`：实际1800秒持续输出，31个结构采样及末尾原shell输入／额度归零。
- `33`、`41–43`、`46–47`、`54–59`：保护进展额度、独立SYNC、服务端限额／旧ACK、UI准入及未投递等待；保留普通copy回归捕获的过宽同步暂停。
- `48–49`：同pane五轮delta／强制checkpoint，记录实际接收字节和最后完整画面；48计数器解析不正确，49修正定宽数字解析。
- `60`／`final-*`：最终普通、race、vet、模块核验及前后986输入／35角色指纹；每轮各3156含子项pass、4skip，无fail。两个资源测试在各自独立显式探针执行，不能因此称race长测通过。
- `evidence-intermediate-*`：两次中间执行。虽各工具执行成功，源码后续改变使guard失败，不计最终冻结检查；未覆盖原失败。
- `40`：固定发行源缺上游tests-rs输入，原psmux完整测试编译失败，未补假文件或删测试。
- `21`、`owned-probe-manifest`：45项实际自有模块，无RPC替身；`62–66`是有明示布局替身的State/watch/IO／首因／wake探针，不能与真实runtime混同。
- `ASD_*-build/prepare`、`fault-rebuild-manifest`、`fault-*-source-manifest`：19个故障角色在当前相同固定源码上的重新构建，原始参数、源码和冻结字节哈希均在。历史golden／兼容对照不重写为本轮源码。
- `final-source-build-audit`、`go-windows-frozen-manifest`、`*-build-info`：normal与私有Windows／native分别列出；四个Go Windows目标及backend测试仅交叉构建。私有runtime含测试注册／clipboard spy，不能发布。
- `67–69`：500行／339设计catalog检查与27个精确映像路径审计；不读argv，无额外kill，不作完整OS／Windows审计。
- `71`／`clean-*-build-info`：准确干净实现提交d2d23c91上的四个Go Windows交叉构建，独立保留modified=false及摘要。没有Windows执行／update contract／便携包验收；前面dirty产物未被覆盖。

`index.json`给出解压前原始大小及压缩文件哈希，`SHA256SUMS`可独立核对归档。二进制、上游源码和临时安装不纳入Git；所有终端内容仅来自公开合成夹具，没有真实Agent／用户终端正文、剪贴板、凭据或内容hash。源／程序哈希只用于构建证据。

本地工作根为`/private/tmp/asd-v2-resync-20261206`。`run_go_checks.py`、`checks.env`、`faults.env`及`rebuild_faults.py`按实际环境归档，绝对路径不是通用安装说明；复测应在新的隔离目录重新prepare并对应调整路径，保持固定ZIP／Cargo.lock、原生与私有target分离及每个角色源码指纹。不要指向日常安装或现有会话。

Windows可执行入口为`tools/ci/windows-transport-v2.ps1`，要求干净的准确提交、显式候选SHA及独立测试程序；8h与短预检分开标记，任一skip／失败不通过。此处没有Windows执行结果或新的accepted runtime/update contract。
