# ADR-0097：真实运行身份与native pane所有权

基线`2366791`，保留原updater／删除／输入／compact及native完成凭据。上一目标轮为设计收口，本轮继续完整A～D实施，先完成正式端点必须使用的运行身份来源。**当前仍没有完整PERSISTENT v2服务、线上input/event/credit/health或delta，不公布base能力、不切默认Dial／runtime。** Windows不连接，不操作用户会话／安装，不推送发布，目标保持active。

## 修改及可证明的边界

- [transport_identity](../../../tools/experiments/psmux-transport-v2/transport_identity.rs)以非零opaque Epoch替代fixture常量。backend进程成功初始化一次；失败不发布、不降级时间／PID／标题。Debug固定redacted。原connection worker取随机值，server主循环不做熵源I/O。
- [transport_native_scope](../../../tools/experiments/psmux-transport-v2/transport_native_scope.rs)把pane生命周期绑定实际QueuedPaneWriter。原writer内仅增加inline `Option<Epoch>`，不另建每pane进程／线程／tracker；View、copy、resize、delivery detach均不替换它。原respawn/heal换writer才换身份；默认Sink拒绝声明native所有权。它不证明pane仍活着，也不替代Session/Run、删除代次、额度或输入权限。
- [transport_scope](../../../tools/experiments/psmux-transport-v2/transport_scope.rs)为独立预期身份保留先收费的ScopeCell，共用32MiB pool；最后Arc归还，资源不足不分配；完整编码成功后才发布。客户端从同一认证连接的固定长度header获得预期scope，不能拿终端JSON自身宣称的scope做授权。
- 原显式env-gated snapshot probe保留version1字节，增加version2验证真实scope，不新增默认服务／capability，不接收输入。仍为4个pending请求、3s producer等待、5s无写进展／30s总写出预算；关闭receiver使迟到请求不可交互。这个桥不等于实际v2绑定完成。

Go产品行为未变，仅测试helper复用有界header读取与真实scope回归。未来实际bound／dispatcher必须复用上述native所有权，同时接通ADR其余守卫；只把运行随机ID写进帧不能解决timeout或赋予输入权限。

## RED／GREEN与真实运行证据

1. OS entropy最初静态Unavailable，真实provider测试RED；改为OS源后GREEN。零值／初始化失败不缓存、8线程共享一次初始化和redacted Debug一并验证。
2. native trait仅默认拒绝时，实际writer合同43 pass／1 fail（not-native-owner）；加入owner字段后44 pass。实际source抽取与原controlled sink／真实Unix PTY回归均保留，默认Sink仍拒绝。
3. 旧`3b9d61b`构建拒绝version2真实身份请求，Go RED；新native源码通过身份测试：不同认证连接binding不同，同backend epoch稳定；copy／resize／关闭View不换原writer身份；同数字pane重生换pane epoch，旧scope被typed decoder拒绝；独立backend进程换backend epoch。
4. scope／memory harness最终67项通过，包括ScopeCell最后owner归还、池满拒绝、原共享池／typed／cache合同。native harness44项与它包含重复基础模块，不相加作为独立覆盖数。

首次真实运行测试有三次夹具失败，未覆盖日志：裸`%pane`在便携隔离注册表上未路由到Session；`session:%pane`按固定parser是window位置；正确`session:.%pane`后，显式Unix string-command respawn又触发固定upstream的Windows shell finder（`/bin/sh`无Windows executable后缀被忽略，回退pwsh.exe）。这些不是身份RED，也不是Windows现场结论。

最终夹具不修改launcher：配置default-shell `/bin/sh`，以empty→default-shell合法respawn清掉原string-command后创建真实native writer。此路径通过，重用数字pane并检验新scope；初始三个失败及结构分类完整保留，不把原生Windows respawn或普通Unix任意command启动称为已通过。测试只操作自有临时backend，清理沿fixture kill-session；无用户正文／输入、剪贴板或终端数据hash。

## 固定源码、API与许可证

Alpha6 source ZIP SHA256仍为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，psmux报告3.4.0。最终prepare148文件与用于native／Windows build的source逐字节一致，Cargo.lock未改。

Windows调用已有windows-sys0.61.2 raw BCryptGenRandom，启用`Win32_Security_Cryptography`，不是新增版本／registry依赖；prepare改为分别记录dependency_lock_unchanged与windows_features_added，不再把Cargo feature变化写成整个依赖配置未变。[Microsoft API文档](https://learn.microsoft.com/en-us/windows/win32/api/bcrypt/nf-bcrypt-bcryptgenrandom)确认system-preferred模式用NULL handle、长度按字节；NTSTATUS按非负成功判定。实际固定0.61.2生成声明与摘要在证据中，不采用Context7返回master高层windows crate的Option签名。

Context7先resolve windows-sys，再query `/microsoft/windows-rs`；仅作为索引与返回值约定说明。Unix本机provider `/dev/urandom`每次16B；[Linux官方man-pages](https://man7.org/linux/man-pages/man4/random.4.html)明确早期启动种子边界，这里不宣称Linux early-boot或所有Unix平台安全性已验。本轮实际平台是macOS，Windows仅交叉构建；Windows API执行仍待原生证据。

身份／scope模块为独立MIT；只调用现有库API，不复制iTerm2／上游终端实现。native writer补丁保持原MIT来源／累计patch流程。

## 全量检查与仍待完成

实际检查、产物与所有失败日志见[证据目录](2026-12-04-terminal-runtime-identity-evidence/README.md)。Windows full psmux包含BCrypt链接的MSVC release交叉构建通过；不是Windows API执行或新runtime profile／便携包接受。Go普通／race各2,609项通过、2项Windows测试跳过，23个测试包通过（另4包无测试）；vet、go mod verify及Windows Go交叉构建通过。822个源码／测试／构建输入在最终复验前后相同，58份owned Rust最大473行；产品Go／Python／PowerShell物理行数检查通过。

剩余：实际认证bind端点及Session/Run／删除代次、input/event schema和dispatcher；原输入payload全预算、release额度、直接Win32证据与单次结果、消费credit、公平writer／health；然后ACK baseline／行delta、完整runtime profile与Windows长闲置／资源／实体反馈。Scope候选不关闭A2、B或Windows纯闲置STAB-018，不把低流量／身份通过当成现场冻结修复。


| 隔离构建产物 | B | SHA256 |
| --- | ---: | --- |
| native psmux | 23,514,496 | `eb13d1b110b63c72febf264bed4f1d3e4a8d86a03a44598bf7fd5f4148768d31` |
| Windows psmux | 9,664,000 | `5e5fe5ef58e747a1605d8988376ede8a610a41b37e2bb7d9d32c65716fbdb0c8` |
| Windows Go ASD | 27,094,528 | `d9bd05b78a31377c3c13558fcee7c60d40087f4ae19fdee1f7c23fe98a3d2e45` |

native版本查询实际为tmux 3.4.0／psmux 3.4.0 (unknown commit)，不能把源码manifest与已发布runtime provenance混为一谈。PE结构检查确认新Windows后端确实链接BCryptGenRandom，不把链接成功称为API运行通过。未生成／接受新runtime profile或完整便携包，Go源码未切v2入口。

细化TC-LIFE-007的native身份与Agent／shell分层，保持原ID、M1、designed/not_run与339设计目录执行基线。目录生成／检查只校验设计，不执行Windows用例；用户普通shell纯闲置／Agent退出后的Windows问题仍分别待验。静态最终日志及链接核对见evidence；没有抬限额、重放输入、修改用户环境或推送发布。

最终静态核对：11份相关Markdown的3,339个相对链接目标存在，source limits／catalog／git diff --check通过；43份证据文件大小与SHA256自检匹配。339设计用例仍217 ready／122 needs_decision，catalog工具执行产品／Windows测试0条。
