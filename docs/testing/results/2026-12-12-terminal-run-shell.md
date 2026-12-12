# ADR-0097：捕获型 run-shell 的有界作业与原来源

从 `67c96664` 接续工作区未提交切片。固定 MIT 上游 `20aa1d7254ee93f64dafa059ef89341d9767470a`、release ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、Cargo.lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e` 不变。独立适配，不复制 iTerm2 源码；没有访问用户终端、配置或剪贴板，没有推送、发布或安装。

## 实际改动

`run-shell` 非 `-b` 的 Main、PERSISTENT 和 one-shot 捕获路径共用原四个 format worker，最多一个从准入到结果实际退休的捕获作业。它只占两个后台位置之一，保留另一个后台位置及两个前台位置；不再每命令创建线程／无界结果 channel。原 `-b` 的不捕获启动路径仍是单独边界，本轮没有签收任意原生命令的全部生命周期。

开始前从原 32MiB pool 原子取得 6MiB 工作区、64KiB 描述符和 16KiB App owner 报价，作业准入使用 20MiB ceiling，保留 12MiB 给其他既有工作。正文至多 65536B、实际 capacity 至多 131072B；session/socket 目标合计至多 65536B，首次克隆前检查。stdout/stderr 合计至多 256KiB；两条私有 pipe 非阻塞观察，超额继续排空并返回整份错误，不截断成成功、不杀进程或重放。原 stdout 后接 stderr、必要换行、lossy UTF-8 和非零退出时仍返回输出的语义保留。

3s 是从原准入起计算的启动期限，并取原 parse owner 更早的期限；不是已启动 shell 的执行超时。worker 在唯一 spawn 前向 Main 复核原 Session、window id、pane weak version／writer epoch／PID／dead。PERSISTENT 连接接入真实关闭监视器；CONTROL 的关闭与开始期限分离。已启动的不透明命令继续排空至实际结束，额度不因关闭／过期提前归还；Main 再次复核后才安装 popup 或交付 reply，迟到结果不转入新 Session。

完成槽固定两项，实际全局作业类上限为一。one-shot response 保留原 slot／租约直至 socket writer 放弃／写完；PERSISTENT 链的容量与单回复完成通道保持到原链退休，失败不放行后续链。Main 每轮最多消费两份，沿原唤醒与 FIFO，不增加轮询线程。native popup 也在替换 Mode 前拒绝超过 u16 行地址范围的文字，保留原界面；捕获器对直接注入的异常旧状态仍保留独立检查。

## RED、修正与失败记录

- 继承的 `02` 原路径三项 RED：池只剩 16KiB 仍启动副作用；10 次请求、Main 不消费仍执行 10 次；旧 Session 结果替换新界面。`04/08` 初步 GREEN 独立保留。
- `12` 超过可寻址行数的结果仍安装永久无法捕获的 popup；修正为替换前整份拒绝。
- `14` 首轮关闭来源测试被沙箱禁止 loopback，不计产品 RED。授权本机 fixture 后 `15` 实际复现已关闭 PERSISTENT 仍创建文件；接入发送路径的关闭监视器后 `17` 对应 GREEN。
- `20` 正常关闭 CONTROL 的原 start 观察仍启动子进程；增加独立来源关闭检查，不能把原输入的“已准入后排空”直接当作新的 shell 副作用授权。
- `26` 异常长 target 在首次复制前没有准入；新增借用长度检查。`31` 的 9 项 native、4 项 collector、1 项 headroom 通过。相邻 popup 8/9：旧测试通过现在应拒绝的构造器建立非法状态，旧 `err().unwrap()` 失败。保留失败日志；新夹具分别核对构造器拒绝和直接注入旧状态的捕获拒绝，没有撤掉原边界。
- `21` 中曾在编译期间短暂改动测试 include，随后恢复；该构建不作为最终证据。最终测试树重新 prepare。修正前 `22/23/24` 产物与最终 `28/29/30` 分开；不把前者结果升级成最终结果。

## 最终验证

- 最终 `36` 定向38项通过，包括9 native、4 collector、1 headroom、18相邻popup、1尺寸和5个保留原断言的上游行为。`37` 完整Rust **5040 pass / 95 fail / 1 ignore**，`47`与上一轮5026/95/1逐名比较，新增／移除失败均0；完整套件仍不标全绿。初轮5033/102/1及7项差集完整保留。
- `41` 七个真实无fault PTY top-level各三轮共27含subtest通过；`42`新增作业与长任务两项race各三轮6通过，均零skip/fail。每轮文件屏障证明第一子进程仍运行，第二个副作用被拒绝；原输入／capture／control各20样本、原Scope／shell及一次执行保持。普通三轮最大值分别433–484µs／838–975µs／629–1183µs；race为2193–2582／4754–7603／1050–1566µs。这是每轮20样本的最大值区间，不是p99、RSS或Windows显示结果。
- 超出256KiB的实际stdout返回整份输出限额错误，未返回部分成功；原stdout＋stderr、Unicode、非零退出／空输出和源期限分别由真实collector、原行为及2.3s长任务回归覆盖。没有用written冒称shell/Agent已接受，raw完整字节和原shell标识另验；私有计数shell关闭line editor，不更改用户设置。
- Go普通／race各2940 pass、243显式环境skip、零fail；vet、mod verify、500行、catalog339及prepare12单测通过。追加测试适配后再次行数／prepare12与catalog检查通过。catalog仍仅设计校验。
- `44`显式profile78 pass、零skip，使用实际固定三文件bundle及最终Unix runtime走普通OpenTerminal；`45`新旧Go/runtime三组合三轮9 pass，`46`普通默认拒绝新候选的两项合同通过。普通默认仍未启用v2。
- 最终native `psmux` 7727288B／SHA256 `25a7ae2b921b5a4701b015edabfc7f99227a89d99e6989810d446efe3a97ccc8`；Windows `psmux.exe` 10891776B／SHA256 `6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6`，Windows只有release交叉构建。ConPTY／OpenConsole沿原摘要，依赖lock不变。汇总驱动最初误把相对历史compact的`dependency_lock_unchanged=false`当作相对前轮失败；改用实际固定lock SHA核对，未修改产品或lock。runtime固定源与最终恢复测试树的base仅两个cfg(test)夹具不同，独立注册／上游适配单列，见`39-production-identity`；没有混称为同一完整测试源manifest。

## 剩余门槛

本轮是隔离 Unix native PTY／原 Main 合同。Windows 交叉构建不等于 Windows 执行；普通 selector 保持关闭；仅显式验收 profile pin 推进到本轮固定 Windows 产物，见 ADR §6.33。新源没有形成已验收的便携整包。按 ADR-0097 §9，Windows 整包安装／升级／回退、实际 Terminal／Agent 交互、慢宿主和 8 小时原 shell 闲置恢复仍需独立完成。长期 options/env、原生创建／console 与不捕获的 `run-shell -b` 等路径仍需各自核对；未据此宣告全部 v2 可用或 release 接受。

用户确认本仓库开源并授权必要源码发送 DeepSeek 后，本轮只读审查调用被 provider 返回解析错误接回，未得到可用审查结论；由 Codex 完成最终代码审查与检查。继承 collector 测试的早期 DeepSeek 草稿来源与本轮调用结果分开，不宣称失败委派完成了审查。

原始结构日志、固定源码 manifests、复跑脚本与校验索引见[证据目录](2026-12-12-terminal-run-shell-evidence/README.md)。不保存用户终端正文或凭据。

## 本地材料与提交

产品／测试／首版证据提交 `a06c55f8958ddd54cbe187c5e76e8dc78ac4268c`。在该干净树构建ordinary／acceptance各4份Windows程序，8份buildinfo均为该revision且`vcs.modified=false`。本地`build/transport-v2-run-shell-a06c55f8-20261212`保存8份EXE、固定runtime3文件、候选源码ZIP／manifest／MIT许可，共14份材料；`48/49`保留逐文件大小／SHA256、源码ZIP全成员校验。后续证据文档提交不冒称该binary源revision，也不把这些散件称为可安装或已验收便携包。

最终172份gzip及解压摘要、索引文件集已逐项核对。原16个确切私有native/test image路径审计0匹配；它不是全部shell或OS子进程审计。所有本轮编译及功能驱动已终结。没有Windows运行、上传、安装或发布，不替代上节门槛。
