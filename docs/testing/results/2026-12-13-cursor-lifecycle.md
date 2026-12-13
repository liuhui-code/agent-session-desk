# 2026-12-13：光标角色归属视图，修复历史页 A-B-A

关联 ADR-0109、FL-018、TC-TRM-020。用户指出：上翻使输入光标不可见后，切到其他Session再切回会重新出现旧光标，并要求参考iTerm2，而非继续局部补丁。

## 上轮问题与本轮合同

ADR-0108的连接级 `wheelBrowsing` 在disconnect清除，但后端历史页仍存活。A→B→A的新连接收到真实CopyMode／offset9和CopyCursor，局部事件标记却已丢失，于是界面再次画出复制光标。上轮断开测试还把“清空事件标记后显示复制光标”写成预期，确认了错误的生命周期。单次滚动及558项旧回归通过不能替代这一不变量。

本轮移除该标记：绘制是“当前已应用终端帧＋当前视图的光标角色”的投影。普通输入光标只按本帧live／copy／offset／Visible与可见几何判定；收到一个CopyCursor本身不构成进入复制导航。显式复制导航使用独立角色，存于Tab视图并绑定SessionID／RunID，连接重建和Tab重排不丢失；确认进入live后结束。新Run或新打开的视图不继承旧角色。选区和搜索分别使用原生坐标，不猜测输入位置。

只在FIFO实际准入后观察用户的角色切换意图，不把意图当输入成功或模式证据；缓存／连接中／待排空输入／尚未越过applied-state fence的帧不能清除原视图角色。原复制模式、offset、输入协议、框架版本、runtime、schema和权限合同保持，不增加历史副本、VT引擎、后台进程或偏好文件。

## iTerm2 一手参考

沿既有固定commit `c9b64756bb9968d2e6404961153e9f26634c8c70`，没有把master混作已验收稳定版：

- `sources/Drawing/iTermTextDrawingHelper.m:4610`：普通光标按逻辑行＋scrollback基数检验可见行，复制模式与普通光标分开处理。
- `sources/TerminalView/PTYTextView.m:2155`：普通cursorCoord与copyMode／copyModeCursorCoord分别传入绘制对象。
- `sources/PTYSession/PTYSession.m:3025`：每Session持自己的SessionView与TextView。
- `sources/TerminalView/PTYScrollView.m:117`：用户滚动状态属于该滚动视图，不是一次传输连接的临时字段。

来源URL、Git blob SHA1与字节数见证据中的 `iterm-reference.json`。GitHub连接器读取固定源，普通web raw读取失败也保留为访问限制；没有复制GPL v3实现或分发iTerm源码。本项目独立实现的是状态归属和光标选择；后端仍是唯一终端／历史权威，不声称完整重现iTerm的本地VT／重流／绝对坐标引擎。

## RED 与回归边界

模型RED在A历史→B实时→A新连接后出现 `X:39 Y:9` 假输入光标。实际Windows RED使用本轮两shell测试＋Go overlay的上次已交付逻辑：A offset9、live hidden、CopyCursor(24,30)，切回A后仍`projected=(true,24,30)`，身份与Run未变化。overlay的原文件来自Git HEAD，原源、overlay与测试二进制分别留摘要；它不是另一份正式产品。

四项生命周期模型覆盖A-B-A新帧、显式复制角色随视图跨重排／重连、不同Run隔离、新live帧结束复制角色、关闭／重开原Run时新视图不继承旧角色；各race重复10次通过。原有滚动／选区／搜索／队列拒绝测试保留，三个旧测试按新合同明确调整：默认历史不自动进入复制导航；显式复制测试先实际按方向键；拒绝准入测试从已进入复制导航的可见光标开始。

实际Windows两shell分别用独立合成PSReadLine history路径，NoProfile且SaveNothing。通过真实Tea输入路径生成80行、保留草稿，检查普通历史A-B-A不露旧光标、B实时光标独立、明确Up后A-B-A仍恢复复制光标、回live仍是原草稿与输入坐标。没有用户终端正文、真实历史或剪贴板／前台API。

## 交付与检查记录

最终补充两个帧边界测试：未确认应用的live帧不能结束复制角色；A旧代次消息不能清除B或A自己的角色。两个测试race重复10次通过，之后完整Go与race各通过1,310项顶层／3,057项含子测试，0失败，186项顶层／243项含子测试跳过。`go vet ./...`、`go mod verify`、两种backend构建标签测试、固定Tea／Ultraviolet源码校验、500行上限和catalog检查通过。原先未加两个补充测试的1,308／3,055计数单独保留，不合计为新增覆盖。

Windows原生第一轮为562项顶层／1,487项含子测试通过，0失败、13跳过；加入两个补充测试后第二轮563／1,488通过、1失败、13跳过。失败为既有实际Codex本地provider测试：观察到working时HTTP请求已为2，夹具却要求恰好1。检查同时发现`generate=false`预热请求与生成共用计数、等待门及问题响应；本轮仅修正该测试夹具，预热不消耗生成门、不发题目，并在失败日志增加分类计数。第二轮旧日志未记录预热次数，不能据此声称已证明该次失败的全部因果。完整日志与失败退出码保留，后续原生复验另列。

完整Go检查之后只有该Windows专用测试文件改变，生产代码及macOS所选测试源一致，摘要差异见`final-full-test-only-followup.json`。Windows的跳过包含需独立桌面／宿主进程入口的门控测试及子进程专用入口；本轮目标光标测试与合成Console鼠标回归确实执行，不以跳过充作通过。

最终Windows原生第三轮：564项顶层／1,489项含子测试通过，0失败、13跳过；实际Codex状态链恢复通过（generation-requests=3，generate-false=0，显式答案回执1），不将本次无预热的通过当作前次失败因果证明。A历史新连接offset9、seq1、旧输入坐标(24,30)，投影为隐藏；显式Up后A-B-A仍保留复制坐标(24,29)。四个精确任务已移除，私有测试镜像残留0，强制结束0，剪贴板API使用0。

2026-12-13 13:46:24 UTC完成Windows demo交付，源码提交`2cd8e6dd6543ab0b2d2a1dac06759f85f944fedc`。普通`go build -trimpath`干净构建，`vcs.modified=false`；新入口`asd-cursor-lifecycle-2cd8e6dd.exe`，28,024,832字节，SHA256 `7a705c3c49b20784d518d155f5a85f7714f08da4073e4a306b1de529bf6d729e`。旧程序保留，alpha原清单备份摘要`b8ec959910a522948a51e8737e0382cc23f6a1f4bfe84d20872ee1290fd0bcdc`，新清单摘要`05e2594e6476ae9cab6752ec7fdd6b915e54e9199fd5f804736b0ee667fbcdba`。原桌面快捷方式仍为 **Agent Session Desk v2 Status Test**；launcher解析到新提交。状态／runtime合同相同，后台runtime精确PID／FILETIME集合4/4不变，用户数据文件读写0，启动工作台0。下次从原入口打开即使用新版本。

本轮证据目录为[2026-12-13-cursor-lifecycle-evidence](2026-12-13-cursor-lifecycle-evidence/)，包含固定源元数据、RED overlay、完整Go JSON日志压缩件、三轮原生日志／原始结果、源码与测试程序指纹、清理与交付回执；`sha256.json`不包含自身。后续文档提交不改变已交付的产品源码。

339个目录用例仍designed/not_run，文档生成不执行产品测试。完整实体滚轮、任意IMEs／Agent、长时间资源与发布接受继续单列。

本轮先发两项只读DeepSeek任务：测试设计草稿实际由v4-pro返回，但“新copy帧就应显示copy cursor”的建议与用户不变量相反，未应用；保留有价值的边界列表。另一项被router因migration／production词返回needs_codex，api_calls0，Codex接手。用户更新AGENTS后，另将独立帧同步回归和已确定合同的ADR文档交由有明确文件所有权的bounded_impl任务；ADR由deepseek-v4-pro实际编写并在隔离环境结构检查通过，Codex审查后集成，修正根因表述、角色结束条件、来源链接及不适用的文档回滚描述。测试实现首个预检查把“no tests to run”的exit0误判完成，空补丁被拒收；收紧为文件存在且两个命名测试实际通过后作一次针对性修正，随后模型请求预算耗尽，api_calls1而无patch，Codex接手测试实现，不再重试或降级模型。不以调用数或预估节省比例衡量成果。
