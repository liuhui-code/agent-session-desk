# 内部 status / Tab 格式生产预算（2026-12-12）

从`4aa5fe61`接续，决策见[ADR-0097 §6.24](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。本轮为本地生产路径修复；Windows离线，不碰用户会话／安装，不推送发布，普通无标签默认仍关闭。

## 可复现断点与修改

固定release源SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`及lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`保持。原`server/helpers.rs::expand_status_formats/list_windows_json_with_tabs`只有AsyncFormatGuard，没有格式producer Scope。原public padding `#{p1048576:#{l:x}}`：`07`status最大单分配1048576B；`15`Tab最大2097330B。Tab的`13`首次运行被本机sandbox拒绝监听器，不算行为RED；`15`获准隔离回环后才确定复现。`03`是test String.as_ref类型推断失败，也不当业务RED。

`render_budget.rs`／`render_tabs.rs`及`render-budget.patch`将真实内部入口接到既有2MiB累计临时／64KiB字符串／65536工作／32深度帽；不提高预算。status-format与literal数组最多64项，Tab窗口最多256。先完整校验／计费literal字宽、终端overrides和窗口身份；装饰失败退为一组完整默认，合法literal配置和window身份保留。身份超限拒绝画面，不拿空名或部分JSON替代。status多字段返回值保留Scope Lease到使用后drop；Tab JSON直接写入有lease的CaptureText，缓存容量真实保留，WinInfo临时值仍在原Scope内退休。Main两处Tab缓存错误不再用`?`退出server，改为原resource-refusal与后续请求/dirty重试。

`16`六项定向全部通过：相同status／Tab padding最大单分配224／256B，literal64KiB及65项拒绝、装饰失败时合法宽度／override不丢、Unicode／引号／换行JSON、原window身份、生产值与缓存持有quote及drop后严格回原基线。原9项render-path async tests保持通过。没有改Agent输入、按键、鼠标、剪贴板或Run语义；内部#()仍走§6.23共享worker和旧TTL。

## 验证范围

本轮完整套件、runtime与本地原生门禁的最终数字见下方封版补记和证据索引。保留所有失败，不将编译或替身标成Windows执行。已有95项Rust失败按名称与上一轮最终结果比较，不能称整个Rust套件通过。

Windows实机、整包升级回退、普通shell／Agent真实键鼠／IME／剪贴板／切会话、慢宿主及8小时原shell闲置仍未执行。已知后续本地项包括Main内部native格式变量／console进程级锁、preview装饰、其他tree/bindings缓存与长期options/env、DumpState自动命名及mixed legacy多pane捕获。本项只签收status／Tab producer，不签收这些范围，也不提前切普通默认。

`17/19`完整Rust为4925通过／95失败／1忽略；与上轮`66-final-full`逐名比较，新增／消失失败各0。保存完整结果，不能称全套绿色。原全局池永久worker的warm fixture保留，没有改变32MiB上限、测试阈值或忽略失败。

`70`Go／race各2939通过／232跳过／0失败；opt-in新增真实后端测试未设置环境时正确跳过。vet、mod verify、500行、catalog339结构和12准备器测试通过。`62`从最终工作树重新准备，306生产成员／197 owned模块逐文件SHA与实际编译的sealed完全一致；恢复测试1716成员。固定lock不变。

`63/64`无fault Unix／Windows release构建完成；`76/77`Windows Main与portable-pty lib测试目标no-run交叉构建完成，没有Windows执行。Unix7472896B、SHA256 `2af5b4bf1ad78101cb6c1a27db21f42b46fbc97b944b8a4d764ac1bcfb40b70f`；Windows10619904B、`66657d92e21d7bd9f7e3c2ff6cad4d1f941894ce10f71fce7893a5a958501451`，ConPTY／OpenConsole与上轮完全相同。只更新显式profile的准确pin。`74`旧Alpha5／当前runtime×历史／当前Go兼容9通过，`75`显式profile backend78通过，包含普通OpenTerminal／私有Unix PTY／wheel／copy／pointer。ordinary仍维持原合同，不能把显式profile通过当普通默认已切换。

构建准备时首个脚本误把sealed父目录传给需要source root的参数，preparer及依赖build在Cargo启动前因缺manifest／cwd退出；`18`保留说明。随后用准确root重新准备，终态成功后才冻结产物；不把bootstrap错误当产品或Windows失败。

`21/22`正式无fault release的19项top-level各3轮，含子项共138通过／0失败／0跳过。新回归经真实AUTH/Main/v2，坏status-left／tab装饰后的CLI dump-state加checkpoint合计10080–13889µs（含CLI进程往返，不标作纯取屏时间）；控制请求仍成功，恢复正常装饰后原shell PID／scope及输入标记保持。双pane、2个700ms helper、后台200行输出下，前台checkpoint736–849µs、输入297–560µs、一次性前台格式19923–21340µs，都在压力结束前完成；只有三样本范围，不当分位数或Windows实体输入延迟。

`80–82`在其他本轮owned构建／测试全部终态后复用原同条件基线：3项／五轮／20场景，含top-level23通过／0失败／0跳过。10000普通输入各轮p99为274–345µs、max347–559µs；5000停读TCP输入p99为324–405µs、max390–760µs。5个120×32普通view的backend RSS增量3063808–3129344B < 原8MiB；一个dense500×200为13811712–14233600B < 原16MiB。全部view关闭、shell仍存活时Go quote五轮均0；OS RSS仍较零view高13635584–14016512B，不标0，不当完整生命周期成本或所有native调用的总帽。

`83/86`正常／100ms慢sink各五轮，11通过／10样本／0失败／0跳过，是原固定Tea实际renderer及ASD本地表单，不是Windows Terminal paint或宿主右侧滚动条。`69`七个精确私有image只读审计无剩余匹配；不包含argv/env/信号，也不是完整shell树清理审计。最终源500行、catalog再次通过。普通默认仍未切：上文列出的本地缺口与Windows门槛继续推进，没有把Windows离线当成所有剩余事项的原因。

本地产品／ADR提交`bd165abe4a9a3eff70f0d3de161d440e95e75d1a`。`87–89`对准确源复查Cargo fresh=true，摘要与冻存runtime一致。`92/93`在该干净提交交叉构建ordinary／acceptance各四个Windows Go程序，八份buildinfo均为准确revision、vcs.modified=false；`build/transport-v2-render-budget-bd165abe-20261212`含八程序、三文件runtime、306成员确定性source ZIP／manifest与MIT共14份，逐项大小及SHA保存。普通与candidate runtime合同不同，材料不等于普通默认portable或更新／回退已验收。没有推送发布。

[125份可复跑证据与两层摘要索引](2026-12-12-terminal-render-format-budget-evidence/README.md)保留源码manifest、RED／GREEN、原失败和最终结果。
