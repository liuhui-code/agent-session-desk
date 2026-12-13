# Windows v2 原生执行与长时测试启动

UTC 2026-12-12开始，Windows 10 10.0.19045；既有私有PowerShell 7.7.0签名Valid，EXE SHA256 `f2833e07a5a7d59153ffc63db83bd6b62f6c63ffd8b5b5099a2feadf6b605336`。通过已配置的windows-pc SSH连接，仅使用新`%USERPROFILE%\asd-v2-acceptance-20261212`目录。用户明确要求开始Windows测试，本轮实际上传9文件的34849981B测试ZIP，SHA256 `980c67d34eac675890e54ddd6f8289163a60c9a6c4c598fc50b5705679c8eb64`；远端ZIP与8个成员摘要均匹配（第9项为manifest）。没有覆盖日常安装或访问用户终端、桌面／剪贴板。

## 固定角色

产品`a06c55f8`的acceptance `asd.exe`／fixture与固定runtime三文件沿[前轮材料](2026-12-12-terminal-run-shell.md)。psmux.exe SHA256 `6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6`。初版Windows-tagged backend测试EXE来自干净`f6b7054d`，其产品Go源相对a06没有变化，仅证据文档有差异；Go1.27.4的Windows test2json独立运行该原生测试EXE。Windows未安装Go，不将本地交叉编译本身计作执行。

## 首次实际结果

- 15:53:07–15:53:20 UTC：`TestWindowsTransportV2CandidateOrdinaryShellIdleAndOriginalRun` **1 pass / 0 fail / 0 skip**。固定bundle／完整16383能力，普通OpenTerminal、原wire binding、原shell PID与Session/Run保持；实际10s空闲后resize及继续输入。只证明该短时合同，不是Windows Terminal桌面、Agent、整包升级回退或8h接受。
- 15:53:48–15:53:54 UTC：五项旧原生后端合同 **4顶层pass / 1顶层fail / 0 skip**。启动／隔离与拒绝子测试／快速退出／原pane删除均通过；CLI独立进程场景启动报`find psmux backend: executable file not found in %PATH%`。原summary的2个fail事件包含package失败，不虚增为两项产品失败。两轮summary均观察到私有映像路径剩余0。
- 初版空数组pipeline没有生成`remaining-images.json`，下载脚本8/10成功、两项缺文件失败保留；不得补造旧时点数组。后续驱动改为明确InputObject。

## 诊断与最小修正

按diagnose依次核对：测试助手丢失bundle路由、产品profile不符、Windows子进程参数丢失。实际调用点直接使用`--backend h.opts.Binary`；newNativeHarness在bundle模式已将Binary清空，helper却不传TerminalBundle。固定产品／runtime未变，修正仅让`productCommand`在bundle模式传`--terminal-bundle`，独立binary模式仍传`--backend`。不修改用户PATH、不用另一runtime或fake替代失败；原CLI完整场景作为RED，随后同场景在新证据目录复验。

源码物理行／catalog339检查及Windows-tag测试交叉编译通过；这三项不能代替后续原生GREEN。该修正提交时8h测试尚未启动；只有复验通过、实际开始及原shell建立证据后才能记为running，结束前不得记pass。

[原始证据目录](2026-12-12-windows-terminal-v2-evidence/README.md)保留角色摘要、首轮结果和驱动；实际复验／长时状态继续追加，不覆盖首轮。


## 原生复验 GREEN

测试助手修正提交 `3653de996670c6257e05877911df57cb9bcb76c1`，固定Windows测试EXE buildinfo为该revision且vcs.modified=false。追加3文件修复ZIP 8792657B／SHA256 `6a596f7b1d3282fa398a350da03bd9deedb29b786716092b92b156dc9575ac15`，只添加新文件名，产品／fixture／runtime原字节不变。第一次修复解包调用因Windows CMD双层编码命令行过长而未执行；随后单层PowerShell调用核对摘要及全新目标文件后成功，没有改执行策略或覆盖初版。

15:59:13–15:59:20 UTC的`native2`：**5顶层pass、6个拒绝子测试pass、零fail/skip**；CLI真实启动、产品进程退出后原fixture存活、重新list/preview保持原Session/Run、显式stop及原进程handle退出均通过。首次4pass/1fail不抹除，也不与本轮重复计为9个独立顶层场景。新的空数组审计文件实际为`[]`，5份结果文件全部下载成功；只审计本次私有映像路径，不声称全机没有别的shell。未重复执行本机全部Go普通／race套件来充当Windows证据；本轮实际变更是Windows-tag测试助手，使用其交叉编译和实际原生场景验证，行数／catalog单列。

## 8小时：启动时记录（最终结果见下节）

一次性任务 `AsdV2Idle8h20261212A06c55f8`，普通用户Interactive／Limited，无重复触发器，9h30m任务限额；test本身9h限额。实际请求于 **2026-12-12 16:00:22 UTC**，测试开始于 **16:00:23.870 UTC**，即北京时间 **2026-12-13 00:00:24**；预计北京时间 **12月13日08:00左右**结束。原driver、test EXE、运行目录和旧结果保持，不自动重启或重放。

控制器PID19680的原创建时间／映像已复核；独立test2json PID20088、backend test PID18200和候选psmux PID22268实际存在。原shell PID3364，创建FILETIME `134415648242896865`，初始独立文件回执于16:00:25 UTC产生。16:03:52 UTC只读检查确认候选psmux实际加载本次bundle中的conpty.dll，SHA256 `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`，观察无错误。上述均为本次私有PID／路径，不扫描用户终端内容，不在闲置期间额外capture或发送输入。

SSH退出重连后任务仍Running、控制器原身份有效、原shell回执存在；LastTaskResult=267009是运行中状态，**不是成功码**。当前没有最终summary，也没有bootstrap失败。活动日志重定向在本轮只读快照中tail为空，未据此虚报逐分钟进展；实际启动证据来自原shell回执、进程身份与已加载模块。8h未完成，不提前签收末尾输入／resize／Session/Run和正常清理，不中止／清理正在运行的测试。

后续只读复查使用归档`read-idle.ps1`，取回最终summary／完整JSONL并核对零skip、原身份、正常退出与残留；最后再移除本次确切任务。不要重跑`start-idle-task.ps1`、原始创建或初始身份写入脚本。Windows Terminal桌面、IME/Agent、慢宿主、整包安装升级回退仍不在本次完成范围；普通v2默认保持关闭。


## 8 小时最终结果（2026-12-13 取回）

北京时间 2026-12-13 00:00:23.870–08:00:26.464 完成，测试耗时 28,802.09 秒；1 顶层 pass、0 fail、0 skip、exit 0。末尾实际输入、resize、原 shell PID 与 Session/Run 保持；完整 JSONL 的最后回执明确 `original_shell_PID_and_Session_Run_preserved=true`。私有映像数组为 `[]`。原始合成结果五文件已取回并与本轮 [默认 v2 证据](2026-12-13-default-v2-windows-click-evidence/README.md) 中 prior-idle8h 分列保存，不能归给后来的 ea5aab0e 普通构建。

准确任务 AsdV2Idle8h20261212A06c55f8 在核对最终结果与原编码 action 后已删除、复查 absent；未重启或重放长时测试。源码默认现按用户新决定／ADR-0098 切为 v2；新 Windows 实际点击仍部分失败，详见[本轮报告](2026-12-13-default-v2-windows-click.md)。
