# 原连接输入隔离：结构证据

基线`76582c0`（产品`9f17429`），macOS darwin/amd64，Go1.27.4／Rust1.95.0／cargo-xwin0.23.0。无Windows连接、用户会话／安装、系统剪贴板或原始用户终端内容；仅公开合成字符串、自有backend／Unix shell／受控sink。源码／构建摘要不属于终端数据hash。

- `origin-red`：修复前实际enqueue错误被旧路径忽略，原连接3s没有分类；该路径没有因这次错误自动退出。
- `handler-red`首次缺执行位，属于保存二进制的夹具准备错误；`handler-red-executable`及`handler-red-backend-probe`修正私有副本执行位后，受控handler失败未分类，原backend只读探针失败，cleanup无法kill-session。源码`?`与probe共同支持该分支的backend退出风险，不将probe单独升级为原shell进程死亡证据。
- `origin-families-green`六种真实入口×enqueue／handler共12组，mixed compact/legacy peer，原shell PID／非export变量、旧owner后续赋值未执行；最终ordinary／race还重新执行此组。正常fixture不含故障模块，`fault-source-manifest`另加一个测试专用文件；不替换原sender／inner，不进入runtime profile。
- `native-origin-red`54 pass／1 fail：原ticket首因为PipeWrite，新同步observer却为Admission；`native-origin-green`55 pass，`native-accepted`最终55 pass，含真实Unix PTY。RED抽取queue、fixture、原payload模块和source SHA单列，不用已修改的work目录冒充RED源码。
- `owner-terminal-red`77 pass／1 fail：共享View失败后关闭writer丢失撤权；修复后78 pass。保存RED owner／fixture并按记录的SHA复原核对，`red-source-verification`全部为true。
- `go-all`是初次完整普通回归的真实失败：原只读burst未收到拒绝。修复后`read-burst-green`连续三次通过，均完整读完16,384条短回复、未触发拒绝；故另抽取真实connection的writer prelude，强制closed＋已知reply拒绝，`writer-boundary-red`80 pass／1 fail，`writer-boundary-green`81 pass。另两种状态保护原View首因和正常关闭；没有复制另一份判断顺序。
- `memory-accepted`78项和`native-accepted`55项与最终prepared相关源41／12成员逐字节相同；`writer-boundary-green`81项另核对最终connection与抽取片段。集合重叠，不相加当独立覆盖。抽取harness不是Windows socket／Win32 API证明。
- `prepared-source-manifest`最终156成员、固定Cargo.lock不变；`source-frozen`834个Go／Rust／构建输入用于复验前后核对。`go-static-source-match`确认既有vet／module verify／Go Windows build对应的760个Go输入未变。
- `native-reconciled-build`与`windows-reconciled-build`对应最终正常source；Windows最终只构建交付使用的psmux bin。之前完整别名及中间owner版本构建分别保留，不能当最终pmux/tmux产物。所有Windows结果仅cross-build，不是原生执行／新bundle。
- `keyboard-body-initial`先比较整个旧SendKeys分支，发现echo_pending_until已移到共用Effects；不是键盘编码变化。明确剔除这一已由dispatcher承接的非编码赋值后，`keyboard-mapping-verification`按rustfmt比较原映射函数体完全相同，包含原Windows Ctrl+C分支。两次结果均保留，不把纯源码对照当Windows按键实测。
- 普通／race最终结果、原始日志与build-products分别记录；static/catalog只验证结构，未执行339条Windows设计目录。日志gzip mtime=0，动态loopback端口脱敏。文件大小与SHA256见`evidence-manifest.json`（不包含本README及manifest本身以免自引用）。

复现先用[prepare](../../../../tools/experiments/psmux-transport-v2/prepare.py)从固定source ZIP建立新目录，再按[实验README](../../../../tools/experiments/psmux-transport-v2/README.md)构建正常及独立fault source，运行Go opt-in用例、memory与native工具；所有destination须新建，memory/native tests固定单线程。native工具只使用测试自有Unix PTY。

实际v2认证端点、input schema／whole-operation／release、异步native结果与Win32、event/credit/health、行delta和完整Windows runtime／8h门禁尚未完成，见[本轮报告](../2026-12-04-terminal-input-origin-isolation.md)。原updater／删除及输入合同保留，不推送发布。
