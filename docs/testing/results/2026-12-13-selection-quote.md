# 2026-12-13→14：选区右键 Add to chat

关联 ADR-0111、FL-002／FL-015／FL-018、TC-DEFER-001。用户明确选择直接引用，不填写标注说明。基线为 `ecccbe08`；新实现、检查和实际 Windows 结果分别记录，未完成的实体鼠标／完整 Agent／资源与发布门槛不提升。

## 实现范围

活动 v2 Tab 的可见原生选区可以无修饰右键打开 Add to chat。单击或 Enter 将原选区转为逐行 Markdown 引用，经同一 Run 的一次 Paste 加到原生输入区，不额外发送 Enter；Esc／Ctrl+C／外部点击或 resize 取消。菜单不增加聊天 composer，不读取系统剪贴板。多行在普通 shell 中仍可能执行，不能将不追加 Enter 夸大为所有 CLI 都只保存草稿。

来源使用原 copy-state 请求与可靠 user_yank 的 request_id 对齐；不会从可见行拼选区或抢占任意下一个复制事件。原回执／事件两种顺序、普通复制／程序 OSC52 的原有路线保持。新引用仅同步借阅正确来源正文，然后以 EventRejected 退休宿主事件，不进行宿主 Claim／OSC52 输出。原生内部复制缓冲区可能正常更新。

原连接、View／Session／Run、backend／command、删除代次及画面在确认时复核，粘贴仍受 native Apply／ACK 和 CopyExit 栅栏约束。取消后的迟到来源不转成系统剪贴板操作。只保留一个有界请求／intent；正文先计量再分配，拒绝空值、非法 UTF-8、控制字符与原生输入字节超界。菜单使用原角色样式，尺寸只在 design_tokens.go 定义。菜单打开本身不授予输入；等待首帧同步时显示 Please wait，同步后确认当前显示选区并捕获该帧，仍由 native exact-frame 栅栏拒绝过时请求。

## RED 与模型证据

- 原源码的右键行为测试实际失败：`right-click selection did not open Add to chat`；原生接口初次编译 RED（接口尚不存在）另存，不当作已执行协议断言。
- 接线后 20×6 菜单测试发现可点击行显示 `Add to ch…`；最小宽度在 token 中改为 22，过小尺寸没有不可见确认区域。
- 协议 peer 验证 C-c 只能作为 copy:key 发送，不能成为实时终端中断；事件先到／回执先到均匹配正确请求，旧 frame／其他 Run／其他请求及程序 OSC52 无法借阅正文，借阅不授予宿主写入。
- 后续真实 ViewBudget 压力 RED 发现未发送的 budget-limit 被误标为不确定；保持 CommandNotSent／已知拒绝语义，容量释放后原连接仍能完成同一选区请求。测试初次变量声明编译错误、修正后的行为 RED overlay 与 GREEN 全部保留，不将编译错误冒充该行为失败。
- 新增同步窗口行为 RED：`right-click during frame sync silently lost the menu`；GREEN 验证菜单立即可见、未同步的 Enter 不写入、同步后使用同一 writer。
- UI 模型覆盖双顺序、普通复制先到、Esc／超时、Run 替换、队列已满、发现未知、控制字符、一次 Paste／无 Enter 和鼠标命中；引用格式覆盖 Unicode、CRLF／CR、空行、字面字符、输入／输出字节边界。较早普通复制恢复时复用既有 pending 槽，避免与其他宿主效果交错丢失。

## Windows 流程与限制

Windows 10 19045 使用既有固定 runtime、实际 Codex 0.173.0、独立 CODEX_HOME／XDG 和空项目；模型响应来自本机受控 provider，无真实云模型、用户凭据、会话或配置。输入通过实际 Tea Program，鼠标事件为测试注入，不能当作实体 Windows Terminal 右键证据。

第一轮：模型全部通过，实际流程在首次连接等待结束时没有可用画面，未进入选区操作。第二轮：增加连接状态和 45 秒夹具等待后已连接，初始生成请求为 2，而 provider 按请求序号返回了 QUOTE_DONE，原断言要求请求数恰为 1；仍未进入选区。第三轮：改为按最新用户正文识别引用请求，连接成功但初始文字留在输入区、provider 请求为 0；没有记录完整原始键盘解码，不能据此断言全部原因。第四轮沿既有 Codex 测试的做法，先观察初始文字可见，再留 250ms 人工提交间隔；原生 input-written 不被视为 agent 接受。该轮进入了真实响应、原草稿和拖选阶段，但右键菜单未出现。新增模型行为 RED 直接复现：同步期间 beginSelectionQuote 直接忽略右键。修复为菜单先显示、动作等待同步；确认捕获当前画面，UI 与测试探针共用 busy 判定，旧 frame 在 native 层仍拒绝。第五轮验证修复后的完整流程。各轮独立目录、原结果和测试程序摘要保留。

第五轮于 2026-12-13 16:13:33 UTC 完成，11 项顶层／19 项含子测试通过，0 失败／0 跳过。实际 Codex 流程 5.26 秒：原回复已显示、原草稿可见、真实原生选区保留、菜单可用、原 native quote Paste 完成；显式 Enter 前 quoted-submissions=0，之后总生成请求 3、引用用户提交 1，正文保留 existing draft 与一份引用，宿主 OSC52=0；原 Session／Run 保持到正常测试清理。Tea Program 正常退出，Manager 对测试 Run 执行 Stop 未报错。

五个精确测试任务均已移除，任务原结果依次为 1／1／1／1／0；暂存目录镜像匹配 0、清理脚本强制结束 0，系统剪贴板 API 调用 0。该镜像匹配范围不是全部共享 runtime／Codex 路径的系统级进程审计，不夸大为完整资源清理验收。前四轮各 9 顶层／17 含子测试通过、1 失败、0 跳过，不抹除、不并为通过。

最终 `go test -json ./...` 与 `go test -race -json ./...` 均 exit 0，各 1,324 顶层／3,081 含子测试通过，186 顶层／243 含子测试条件跳过，24 包通过／5 包无测试；vet、module verify、500 物理行、gofmt、catalog --generated 与 diff 检查通过。较早 1,323／3,080 的多次完整检查单列于摘要，不合计为新增覆盖。

[证据目录](2026-12-13-selection-quote-evidence/)保存 RED／窄菜单失败／压力 RED overlay 摘录、五轮 Windows 原始结果、最终完整 Go JSON 压缩日志、实际驱动／清理回执、各测试程序摘要与最终 Go 源文件摘要。前四轮构建与最终源码存在后续修正，不把它们当作最终二进制验证；仅第五轮及最后完整检查对应最终功能。实体宿主右键、其他 Agent／输入法／多行与离屏选择矩阵、长时间资源及公开发布继续开放。

## 委派

DeepSeek v4 Pro 完成一项只读接口核查；其结论仅覆盖提供的文件，Codex 随后核查可靠 HostClipboardIntent 的原请求关联。两个 bounded_impl 任务没有可应用补丁：格式化任务一次模型请求后预算耗尽；菜单任务被 router 的 protected `token` 命中转回 Codex，api_calls=0。未重试、未降级或规避路由。全部实现和测试由 Codex 接手，最终补丁均由 Codex 审查；不以调用数或预估节省比例冒充交付。

339 项 catalog 仍 designed/not_run；JSON 案例与派生文档已更新，实际局部证据另存，不将文档检查当作产品执行。


## Demo 交付

2026-12-13 16:22:07 UTC（本地 12 月 14 日）更新原 **Agent Session Desk v2 Status Test** 入口，源码提交 `68d2fbf46c3abcdc354fa46497375b3712652d49`。所有受测 Go 文件摘要与交付构建一致；普通 `go build -trimpath`，`vcs.modified=false`。新程序 `asd-selection-quote-68d2fbf4.exe`，28,120,064 字节，SHA256 `76cb7e68268fe218436399011f441e2659a7d410c46d1363324c8c89e876c1a2`。

原 launcher 已解析到新提交；快捷方式不变、旧程序保留，metadata v12／ui v7 和固定 runtime 合同不变。旧清单非覆盖备份摘要 `98047a7a4ff4fb7e3a8453623b6ded5bba5784de71ee8d6437ea70748d9d15aa`，新清单摘要 `e90219eb5c52e1b46838d7c0635cb0b6ea4c9a041648fddb41ac5daee4bb9511`。交付前后后台 runtime 的 PID／FILETIME 精确集合 4/4 不变；更新脚本未访问用户会话数据文件、未启动工作台。下次从原快捷方式打开即可使用。

[交付回执与实际脚本](2026-12-13-selection-quote-evidence/demo/)独立保存。后续文档提交不改变已交付产品源码；没有推送或公开发布，不把此次后台 runtime 身份保持夸大为所有子 agent 状态／完整资源验收。
