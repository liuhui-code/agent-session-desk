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

源码物理行／catalog339检查及Windows-tag测试交叉编译通过；这三项不能代替后续原生GREEN。8h测试当前尚未启动；只有复验通过、实际开始及原shell建立证据后才能记为running，结束前不得记pass。

[原始证据目录](2026-12-12-windows-terminal-v2-evidence/README.md)保留角色摘要、首轮结果和驱动；实际复验／长时状态继续追加，不覆盖首轮。
