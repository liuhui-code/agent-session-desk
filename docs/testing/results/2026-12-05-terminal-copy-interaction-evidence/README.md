# copy interaction 本地证据清单

对应[报告](../2026-12-05-terminal-copy-interaction.md)与 ADR-0097 §4.25。233份原始条目 gzip 固定mtime归档，234个索引文件共1,579,587 B；`index.json`同时记录解压前后摘要，`SHA256SUMS`校验存储文件。没有程序二进制、用户会话／剪贴板／表单正文。源码／二进制hash用于构建身份，不是终端内容摘要。

- `01`～`82`：完整RED／GREEN、夹具失败、定向检查、原生／Win交叉构建和门禁日志；没有运行成功的03 exact零项不算RED。66源审计在第22角色尚未完成时拒绝，67／81在所有构建齐备后通过，不削弱断言。
- `gate-pre-unknown-bit-*`：最初完整普通检查的旧未知能力位断言失败；`gate-pre-rejected-mutation-*`：修正断言后的909输入版本通过，但尚无新wire拒绝屏障修复。均保留，不能代替最终结果或累加通过数。
- `gate-normal-test`／`gate-race-test`／`gate-go-check-*`：最终普通／race各2,980 pass、2 Windows skip，1,253顶层通过，23测试package／4无测试package；`gate-verified-go-before/after`的910输入完全一致。
- `gate-native-builds`／`gate-source-final-audit`及各 `*-source-manifest`：22角色、102模块的完整来源／patch／二进制大小与SHA256，普通runtime不注册v2。`schema-final-*`、`event-final-*`、`native-delivery-final-*`、`console-mouse-final-*`分别记录真实模块与替身边界。
- `control-results`／`control-builds`、`effect-bypass-*`／`binding-bypass-*`：source-2的明确负控及预期失败，测试clipboard替身先被legacy控制证明有效。不是最终正常runtime，也没有OS clipboard。
- `gate-windows-products*`：按阶段保留Go Win交叉产物；无后缀的是最终版本。`gate-windows-psmux`是最终冻结普通源的Win交叉构建，未执行。Windows实体及完整候选D门禁未通过。
- `rejected-*overlay`／`rejected_*go`：在第一轮源码冻结期间用Go overlay独立证明refusal后的信用缺口，再应用正式源码、确认后继输入单次递送；最终门禁重新执行。

复查：在本目录运行 `shasum -a 256 -c SHA256SUMS`；例如 `gzip -dc 76-final-complete-checks.log.gz`查看最后一轮结果。`archive.py.gz`、构建／检查脚本保存当时绝对的隔离目录；复跑应换成新的自有临时目录，不能指向用户安装。原生源码用固定ZIP与当提交的prepare脚本重新生成，勿把测试注入作为生产入口。

Windows离线。Unix PTY／替身Writer、惰性Win32 API与交叉构建均不计Windows实机；默认v2关闭，未推送／发布／部署。
