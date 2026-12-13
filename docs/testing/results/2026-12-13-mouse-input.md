# 2026-12-13：终端命令行鼠标乱码修复

关联 [ADR-0107](../../adr/0107-host-mouse-input-boundary.md)、FL-018、TC-TRM-020。用户在终端命令行观察到 `7;10M`、`M[<35;20;9M`，不知道触发操作；历史命令补全暂缓整合，先处理输入损坏。

## 复现与修复

先按 diagnose 的证据循环列出并区分鼠标拆包超时、Windows 输入缓冲区复用、子程序鼠标转发三项假设；检查现有转发没有找到无条件 SendText 路径。固定 UV 输入回放则得到两个独立 RED：`ESC[<35;` 后延迟70ms，后缀变成 `7;10M` 普通按键；同一 Windows 缓冲区经 channel 交接后复用，已发布内容变成 `M[<35;20;9M`。实际 Tea Program 的原依赖 RED 为 `text="echo7;10MZ" mouse=0`。

补丁在原版本上发布独占字节包；已经识别 `ESC[<` 的 SGR 报文跨 Escape 超时保留协议身份，最多64字节，过长参数丢弃至边界；完整报文仍由原 decoder 解释。不按文字特征过滤，所以用户真实键入／粘贴相同字符逐字保留。裸 ESC／ESC[ 超时后的歧义仍沿上游键盘合同；不承诺猜测任意传输中断。

固定 source ZIP／H1、原测试／MIT LICENSE 和逐文件摘要保留在 `third_party/ultraviolet/ASD_SOURCE.json`；补丁／准备器在 `tools/experiments/ultraviolet-input/`，沿既有 Go AST 分片，无500行豁免；没有更换 psmux／ConPTY、升级依赖或迁移用户数据。发行打包显式收录 UV 许可证。Context7 只提供 Tea beta.6 通用文档和非精确 UV 索引，实际以已固定 Tea2.1.2／UV 源码为准，未据此升级。

## 实际检查

原 UV 完整保留测试从根父依赖图执行 `go test -race -count=1 -timeout=3m github.com/charmbracelet/ultraviolet/...`，五个 package 通过；Tea 原测试通过 `test_fixed_tea.py` 的临时 dev modfile 全套 race 通过。新增回归覆盖已识别前缀的超时分片、所有快速拆包位置、缓冲区交接、真正 Tea 输入循环、普通文字／paste、过长恢复和独立 Escape。两个既有 Tab 测试原来以缓存画面判断异步 open 已结束，本轮出现过提前断言；仅测试增加连接就绪条件，原身份／无额外输入断言保留，两个用例 race 各重复100次通过。

本机最终完整 Go／race、vet、mod verify、两种 backend build tags、固定 Tea／UV 摘要、source limits 和 catalog 的命令／退出码见证据目录检查清单。Go／race 各3041通过（1298顶层）、243 skip（186顶层），skip 包含各 opt-in 平台／fixture；不能算原生接受。CI Python17测试、package Python2测试通过。TC-TRM-020 只扩充设计并再生成；339例仍保持 designed/not_run，catalog不执行产品测试。workflow 新增 UV 原测试和 Windows Console专项，不声明 GitHub workflow 已运行。

## Windows 原生范围与对照

在 Windows 10.0.19045 AMD64 主机私有目录，用固定公开 fixture 输入和原隔离 runtime 跑真实 exe；TEMP／XDG 指向本任务测试目录，未读用户命令历史。私有 ConPTY 子进程显式绑定自己的 CONIN$／CONOUT$、os.Stdin 与 Windows STD_INPUT_HANDLE，确保走实际 UV Windows Console reader。固定 Tea 不设置 UV 可选原始 MOUSE_EVENT adapter；其实际 VT 输入路径是 Unicode KEY_EVENT 字符序列，本用例直接向私有 Console buffer 写同样记录，不向用户桌面投递事件。

最终 native6：完整 UI **551顶层／1472含子测试通过，0失败，13 skip**（含仅供私有子进程执行的 helper，其他原 opt-in skip 见日志）。专项70ms拆包加2000条报告得到2001个 motion，普通 `NORMAL 7;10M M[<35;20;9MZ` 完整，子进程exit0，输入模式503→503。全部原 shell／创建场景亦在该全套实际执行，不能把原有skip抹去。

另用原始未修复 UV、相同最终测试与父依赖图构建 baseline，实际 Windows RED：`Text:7;10MNORMAL 7;10M M[<35;20;9MZ Motions:2000`；子进程正常退出和模式恢复，失败是多出的命令文字。baseline 不替换产品依赖或 demo。

原生测试驱动前四轮失败保留：native1 使用继承标准句柄，未隔离正确 Console；native2 打开私有 CONIN$ 但不匹配 UV 的 os.Stdin／STD句柄条件，走 fallback，超时后强制清理本任务自己的子进程；native3 同一路径问题再现，另一次同范围强制清理；native4 修正句柄后普通输入正确，但注入原始 MOUSE_EVENT 被当前 Tea 路径忽略，mouse=0。native5 改用实际 VT KEY_EVENT 后专项通过，全套仍被第二处旧 Tab 异步等待断言拦下；native6 修正该测试等待后全套通过。两次强制清理均只属于失败私有 child，最终专项无强制结束。早期驱动二进制hash／日志／启动脚本保留，中间测试源未逐轮完整留存，不能把早期结果移记最终 source。

准备／验证失败也保留：原模块独立测试最初需未缓存的旧 dev 依赖，改用真实父依赖图；首版 paste测试错误地假设仅一个事件，改为在原 PasteStart／Paste／PasteEnd 中核对 payload；前三次 AST分片缺Windows／container/list／internal/lru包名，修正映射后生成；本机 final1 全套通过；final2在网络沙箱不能bind localhost，完整复验须允许本地回环；新ADR加入后catalog提示覆盖表过期，重新render/check。均不计产品通过。

## 交付与限制

实现已提交 `765c134160ded24935e3cc60949fc91d7bea3dac`。clean ordinary Windows 构建 `asd-mouse-input-765c1341.exe`，SHA256 `b5d3777033716e8a2ce71590c3763d4fee214e9b8f7a71291d0cdac0137a7b23`，28,019,200字节，`vcs.modified=false`；已经暂存到 Windows 私有测试目录并核验三个交付输入与新旧 compatibility。用户确认退出后，2026-12-13T12:44:44Z 已完成原 demo 离线原子切换；原 `Agent Session Desk v2 Status Test` 快捷方式解析到 clean765c1341，原程序与 alpha 备份保留。切换前后3/3后台 runtime 的 PID／FILETIME完全相同，用户data文件读写0、启动工作台0，compatibility和快捷方式摘要保持。原MIT许可证以 `ultraviolet-LICENSE.txt` 随 demo 保留；交付凭据 `demo-delivery.json` 记录新清单摘要 `ec5144cb0003ccd0e51bb62347278da440dd833189086103305e9724c8a324e3`。更新只允许无打开的 demo UI、持有 updater lock、无 pending／intent、原 alpha hash未变化且新旧 compatibility完全相同。后台 psmux 原身份必须前后保持，不关闭用户 Run，不启动用户工作台。

这是固定输入边界及实际 Windows Console 合成报告的局部证据，未模拟用户当时全部现场，不等同实体鼠标／Windows Terminal全部版本／任意网络拆包／IME／真实Agent或发布接受。报告所有命令正文均为公开合成数据；无剪贴板、用户历史或前台输入API。实际源码、原始失败、最终日志、清理和摘要均见[证据目录](2026-12-13-mouse-input-evidence/)。

本轮曾尝试 CodexSaver 只读调查，路由因 protected 词 `key` 返回 needs_codex，api_calls=0，未得到worker实现；由Codex接手完成补丁审查及上述真实检查。较早 history 建议的 deepseek-v4-pro 静态草稿未应用到这项修复。
