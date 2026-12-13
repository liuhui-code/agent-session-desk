# 2026-12-13 新建终端首条命令

范围：[ADR-0106](../../adr/0106-new-terminal-first-command.md)。用户纠正第二字段应在普通终端启动后作为第一条命令执行，即使命令失败仍可使用窗口。本轮不改变已有会话或直接CLI／配置启动。

## 实现与 RED→GREEN

修改前基线 `c245d5d4`。先补 `TestFirstCommandCreatesOrdinaryTerminalInsteadOfResolvingCommand`，实际 RED 为终端 executable 得到 `asd_command_that_does_not_exist_2718`，而非普通 shell。切换到 shell 启动参数后 GREEN；默认目录／环境、组和名称仍保留。原直接argv、提前拒绝未闭引号、清空默认环境三类表单断言按用户新决定替换，CLI／配置／批处理直接启动与明确恢复原快照的原测试保持。

实现使用普通交互shell的启动命令，不通过首次连接后模拟输入，也不在重连时补发。Windows UTF-16LE／Base64 编码保持原始表达式，`-NoExit`保留原PowerShell；字段标签改为First command。命令失败和语法报错留给shell。最近快照结构不变，快速新建新Run可复用启动配置。

本机定向session／UI通过；Unix进程实测命令不存在、false、语法错误后仍能执行后续输入，cd与导出环境保持。Unix未导出局部变量／函数不承诺跨exec保留，不算tmux／实体交互接受。

## 完整检查与原生结果

完整普通Go与race各 **3039 含子项／1296 顶层通过**，243／186条件跳过，零失败；vet、module verify、transportv2runtime／compactruntime后端profile、500行门禁、catalog --generated与diff检查通过。最后仅改Windows专用测试夹具的绑定／帧释放和普通变量常量，产品代码与Darwin所编译测试未变；最终Windows二进制重新编译并实测，不把前轮失败算通过。339目录用例仍保留designed/not_run。

Windows最终UI **548 顶层／1469 含子项通过，12条件跳过，零失败**（以原始日志统计为准）。新增五个真实PowerShell场景经过实际表单submit回调、Manager、SQLite、固定psmux／ConPTY，再连接原终端输入：成功、命令不存在、throw、原生程序返回37、未闭引号语法错误。五者均到达提示符并执行后续命令；成功场景的普通变量与中文目录保持。关闭客户端后重连，Session／Run／pane、PowerShell PID／FILETIME与状态保持；合法启动表达式的文件计数均为1，语法错误无部分脚本执行，也未在重连时再次执行。提示符只证明shell可接输入，不证明Agent ready。

前两轮原生套件均失败：第一轮驱动未绑定ViewTarget即Next／写入，五个子项及父项报告`view-target: unbound`；第二轮只补Next仍缺显式本地Session／Run授权绑定，也被拒绝。最终驱动按现有`BindViewTarget → Next → ApplyViewTarget → Release`流程管理帧并在重连时使用新generation；同步把成功夹具改为普通变量而非global变量。只修驱动，未放宽产品守卫。三轮日志／结果与各测试exe指纹分开保留，不相加统计。

两份CodexSaver只读调查／测试设计包均使用配置的`deepseek-v4-pro`，约62秒后因`response interrupted (IncompleteRead)`失败，没有可用结论或补丁。Codex直接接管实现、测试、最终审查和实机验证，没有盲目重试。

本轮是隔离原生进程／模型集成验证，未操作用户工作台、剪贴板或实体桌面输入；不等于Windows Terminal实体交互、真实Agent通过本表单启动、IME、长期资源或整体验收。完整依据见[证据目录](2026-12-13-initial-command-evidence/index.json)。三项精确测试任务已移除，隔离测试／测试runtime镜像剩余0、强制停止0；Windows回执原始CRLF另存.raw.gz，文本为LF投影。demo交付见下节。


## Windows demo 已更新

产品提交 `329a7b3b9fb00e24fc691a741faab3f1d9e8ba23`，普通无实验tag构建、`vcs.modified=false`，程序SHA256 `a8373f537b885238d844c69368b90330f6a23c2b70d0cf6424cf237f8bbe856b`。三项传输产物（新程序、最终UI测试exe、公开夹具ZIP）在Windows逐一核对SHA256通过；测试exe与正式程序分列，不把其构建／执行身份混同。buildinfo原始尾tab另存raw.gz，可读文本去尾空白。

于 **2026-12-13 19:22:44 北京时间**在原更新锁内完成：先确认原UI关闭、alpha未变且无pending／intent，非覆盖备份 `alpha.before-first-command-329a7b3b.json`，同目录原子切换到 `asd-first-command-329a7b3b.exe`。原 **Agent Session Desk v2 Status Test** 快捷方式文件哈希不变，固定launcher实际probe解析clean `329a7b3b`；旧程序保留，新alpha SHA256 `7136adfc5f2442759f5e6fc3f1db6c8b9ea00a46409d973039f0964ecc474c83`。

namespace／格式／runtime合同保持，psmux仍为`1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`；原 **2/2** 后台runtime的PID／FILETIME集合在交付前后相同（仅归档数量与相等结果）。用户data文件读写均0，未启动用户工作台。重新双击原快捷方式即可使用；本次没有公开发布或替换历史Alpha附件。
