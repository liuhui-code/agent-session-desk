# ADR-0097：显式 Connection、Screen 所有权及程序鼠标接入

## 范围与启用状态

从本地 `886e811` 继续，保留 updater、紧凑帧及删除会话成果。本阶段不是完整 A～D 验收：正常 runtime 未注册 v2、默认 Dial／Manager／UI 选择仍使用原路径，没有推送、发布、部署或操作用户安装／会话。Windows 离线，没有连接实机。

沿用 [ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md) 的固定来源、独立实现及许可证边界。本阶段没有复制 iTerm2 源码，没有调整既定 2 MiB 逻辑画面、64 KiB 物理记录、8 KiB control、96 KiB action、Go 8 MiB view budget 或后端共同 32 MiB 配额。

## 接入结果

| 路径 | 实现与实际边界 |
| --- | --- |
| Manager → Backend | 显式 `OpenTerminalV2Candidate`复用原 endpoint、实际 pane、bundle／认证及能力核对；持久 tombstone 在打开前后检查，中途删除／取消只关闭新 view，不 stop／start Run。默认 OpenTerminal 不调用它 |
| Connection → UI | `PSMuxV2Connection`接原 workspace writer；`ViewTarget`带 Session／Run、view generation 和创建时的 deletion generation。首帧前 bind，应用帧时再验；disconnect／删除先 revoke，旧对象不能改 Run 或重新授权 |
| Screen | metadata 先付费；行／run／颜色借用唯一 packed typed owner。所有消息转移、迟到、取消、替换、关闭、删除和 cache 淘汰有 Release；cache 深拷贝、无实时 frame 权限，仍四项／512 KiB |
| ACK／错误 | UI 应用画面仅把 ACK 放到保留槽，由原唯一 writer 写；不等待 socket 或下一键。后继输入等原 Write 完成。core 首因及声明／已读字节穿过适配器，不能改成泛化 closed |
| 程序鼠标 | 可选 `program-mouse-v1`，仅隔离候选声明；有限语义 schema 和基线、每 binding 两项手势、三种修饰及原输入顺序。press 前预付真实 release 的 Go 编码／operation、后端 Main／模式查询／原生完成及 payload |
| receiver／metadata | 每连接预付 96 KiB input scratch 与 8 KiB control scratch；Input 256 KiB payload、32×4 KiB metadata。普通最多 30 项／248 KiB，最后两项／8 KiB 留给真实 release；Main response 单项 try_send，不在 Main 等待或丢弃失败 |
| 模式／编码 | 实时跟踪模式区分 press、release、button motion、hover；按 legacy／UTF8／SGR 编码。不能表达的 legacy 坐标拒绝，不 wrap／截断。mode-ignored 不冒称 native written |
| UI 能力 | 不能只因实现了 Mouse 接口就认为已选择能力；显式 availability 保护不支持的连接。尚未开始的已知 mode／capacity 拒绝保留连接；native／协议失败及不确定输入仍只读终止 |

关键入口：[Connection](../../../internal/terminal/v2_connection.go)、[mouse sender](../../../internal/terminal/v2_mouse.go)、[packed rows](../../../internal/terminal/screen_rows.go)、[workspace owner](../../../internal/ui/workspace_screen_owner.go)、[Manager](../../../internal/manager/terminal_v2.go)、[native RPC](../../../tools/experiments/psmux-transport-v2/transport_mouse_rpc.rs)、[gesture ledger](../../../tools/experiments/psmux-transport-v2/transport_mouse_gestures.rs)。

适配器本阶段仍复用既有 Refresh 节奏，不新增轮询线程；一个 Next／原 writer operation 在途。完整复制按键、指针／yank、可靠 host 交接、自动画面同步、行 delta、共同资源与公平性不是此接口“存在”即成立。

## RED → GREEN 与可执行证据

| 行为 | 失败与修复后证据 |
| --- | --- |
| 释放 schema、编码／目标 API | 01／03／11／20／33／41／49／56／58 缺入口的编译 RED 与其后对应 GREEN；编译 RED 与实际行为失败分开 |
| 迟到 UI 帧／cache owner | 07 实际残留 1,640 B、09 替换／cache owner 失败；08／10 归还；13 未 bind 的真实 UI 路径失败，14 复验 |
| applied ACK | 15 实际不排 ACK；16／17 不阻塞 UI、无下一键也能发送；原 Write 返回前不能交付输入成功 |
| dense Screen | 46 合法 2,018,629 B 画面在第一份投影即 budget-limit；47／55／99 保留旧、新两屏及原样式，不增预算 |
| 输入／鼠标 | 17 Enter／BTab／Unicode／paste 单次；60 六种鼠标 action 同手势；62 Go 协议 peer 在 30 普通项及满 view 配额下仍接真实 release |
| 实际 backend／shell | 45 经过实际 auth、metadata、capability 和候选 Backend，撤权后用旧协议确认同 shell PID／计数仍在。44 的 Unix literal backslash fixture 路径问题保留；仅镜像夹具 endpoint，不改 Windows 产品路径 |
| 实际程序鼠标 | 63 旧二进制拒绝新能力；68 新构建仍因服务 bind mask 漏位而拒绝，修正后 77 逐字节六种 SGR 事件各一次；97 另证 legacy、UTF8 及 500×200 坐标；退出合成前台仍回原 shell |
| UI 完整输入链 | 26 UI → 实际 Go wire 的 paste／删除／剩余 Run；78／89 UI 鼠标 press → drag → release 经原队列，能力未选择不接管手势 |
| 中途删除 | 82 实际在 Backend 返回前提交 tombstone，旧 view 仍交付；84 后检查拒绝并关闭原 view，未改变 Run lifetime |
| 首因保留 | 95 实际 producer-timeout 被适配器改成 view-target closed；96 原 peer-endpoint 原因、declared=123／read=17 保留 |
| 历史 cursor | 98 CopyMode／scroll offset 都错误显示 live cursor；99 隐藏 live cursor，不覆盖真实 CopyCursor |
| 无手势 ID 的空报告 | 103 classifier API RED；105 68项合同；110 实际原队列对 hover／wheel 产生 NoQueuedEvidence 时错误断连；112 原队列实际复验通过：按 mouse operation 分类，received 后明确 mode-ignored，仍可继续输入及回原 shell |
| 松开拒绝安全收尾 | 124 实际native-capacity拒绝真实up后仍可重新授权旧binding；126 原binding以mouse-release-unconfirmed终止，不合成up，测试独立控制确认原shell仍在 |
| 持键与坐标空间 | 115 实际resize越过已written手势，116 拒绝state mutation但普通文字和真实up仍可用；118 外来client改变坐标空间时只撤销原binding，无合成up，保留旧完整画面。117是fixture字段名编译失败单列 |
| 稀疏 delta | 101 直接投影被误认为完整 Screen；102 在 C 重建接通前明确 checkpoint-required，并回收 owner |

24／25 是 UI fixture 错用不存在类型，34 是测试导入缺失，43 是 fixture Preview 返回类型，59 是 sender 字段缺失，85 是未用导入；88 是测试注册插到 Rust inner attribute 前。均保留原日志，不能当产品运行失败或通过。Windows cargo-xwin 第一次因沙箱禁止更新自己的 clang-cl 缓存链接而失败；隔离构建重试单列，不涉及用户 Windows。

## 实际字节、配额与模式

500×200 每屏 200 行、每行 160 个 run，共 32,000 个样式段。wire 每屏 **2,018,629 B**；两份完整 typed owner 加 Screen metadata 共 **7,635,802 B**。这是原 8 MiB 准入合同的实测记账值；不是进程 RSS、renderer 临时分配或完整 A 的工作集通过。新 API 避免整屏第二套 Run／颜色数组；异步 Markdown 解析克隆有界目标，snapshot 深拷贝可独立于原帧生存，copy overlay 可覆盖 packed 颜色。

后端 quota 压力 fixture 94：press 退休后及 **release 解析后的接管点** 各记录 **33,554,432／33,554,432 B**；普通 drag 明确 native-capacity，原 release 仍用专用 Main token、已预付 mode query 和 native fence 完成。release 退休记录 **33,543,152 B**，因为其预付对象已陆续释放。不声称从字节装配到 native 返回全程满额：原 Ingress 的独立满额装配、pooled parser 及 native reservation 合同分别覆盖；这也不是实际 32 MiB RSS／连续内存压力。

真实前台是公开 Python raw reader，PTY 属隔离 /bin/sh；SGR 六类 action 加全部三 modifier 精确匹配，无额外字节，原 shell 身份延续。legacy 与 UTF8 用独立字节常量核对，UTF8 覆盖 499,199；没有用“屏幕看起来正常”替代输入结果。程序文本、IME 或其他信号的旧回归仍保留，不扩展宿主实际未交付的事件。

Windows 保留固定上游 combined routing，不把 Unix pipe 改法直接套到 ConPTY。当前非 SGR，以及需 record bypass 的带 modifier 事件在副作用前 native-unsupported；这属于未完成适配范围。桥接／系统 ConPTY／固定 DLL、Win32 实际条数、是否双渠道重复、foreground／mode、实体鼠标及宿主滚动条没有本轮实机证据。

## 最终检查与证据

最终普通／race分别 **2,913 pass／2 skip**，1,223个顶层通过、23个测试package通过及4个无测试package；普通189.490s、race203.715s，零失败。skip为Windows专属测试，没有替换成假原生结果。vet1.454s、go mod verify2.297s通过；三项专门原生回归（释放拒绝、空报告、满额接管）均通过。检查前后887份Go／模块输入逐一相同。首轮207.051s的完整失败仅旧unknown=256断言，与已分配mouse位冲突；保留原记录并改用未分配512，新增依赖／未知位回归后完整复验，没有降低门槛。

最终fixed source包含99个owned module，20套实际源码／native构建各自核对manifest和二进制大小／SHA256；124份自有Rust文件及产品Go／Python／PowerShell均≤500物理行。69项schema／outcome合同、105项原队列合同（2.08s）通过。Input轮询／派发、slots、event、memory及三类Win32 API替身通过；wake／deadline／failure探针随接口调整RPC／Input／gesture layout stand-ins后复验，不能当实际鼠标／Windows ABI／进程工作集。deadline探针另须本机loopback权限：10s物理input-start截止、66个完整control及阻塞Write2102ms撤权均通过，释放后pool回baseline。初次stub编译失败与沙箱拒绝监听保留。

初轮17角色和Windows构建完成后修复无手势ID空报告；第二轮19角色后补真实release拒绝安全收尾；这些成功产物仅作intermediate，最终从verified-source再建20角色和Windows。中间43份二进制保留独立摘要（1,073,114,696 B），不混算最终验收。Windows仅交叉构建，没有执行程序、ConPTY全包／更新回退或实体验收；Rust最终MSVC release构建4m30s。Go交叉构建后仅修改wirev2测试表，四个产物实际构建输入未变。

| 交叉构建产物 | 字节 | SHA256 |
| --- | ---: | --- |
| cli-windows.test.exe | 28306944 | `ac392b72e753b96deaffe6d1b5d9f876336339c69f71f76352e1dd977324a36b` |
| asd.exe | 27162624 | `1c00062590fe51b4be9f8c1278d17e88e006ec0f36622545d443c6b295c21fa2` |
| terminal-windows.test.exe | 8571392 | `dbc293ee8f079827f768e2643ee21b30ef57a8648859a83bdf85312c60838453` |
| ui-windows.test.exe | 27593728 | `a9913224b09fc3a842fa6233108da6e3094ea182f8c2cdd94fd8b9422389ae45` |
| psmux-windows.exe | 9836032 | `74e451e7b0b4e9ace22b8288fad175d554ca0ad0f41933b284bc2f71edf9298f` |

339 catalog仍designed／not_run，结构／generated检查及diff检查通过；1106个相对文档链接目标存在。实际本地结果另存，不回填Windows E2E执行。归档806份原始项／808份存储摘要项共6,236,481 B，72份源树／181份不同变更源码内容寻址去重；逐项解压、原始／存储摘要与无可执行payload检查通过。
[原始日志／构建／源码指纹](2026-12-05-terminal-connection-and-mouse-evidence/README.md)保存至独立evidence目录；只含公开合成内容与结构数据，不含用户终端正文、输入、凭据或可执行 payload。339 catalog 的 designed／not_run 保持，设计补步骤不转换为 Windows E2E 执行。

## 下一步及尚未验收

1. B：copy 交互与原键绑定、copy release／yank 的可靠事件及 host 串行单次副作用；当前仍不能宣布完整可交互 checkpoint 基础。
2. A／B：全部队列／owner 的共同资源账、实际 heap／RSS、慢 Main／native／socket／宿主写出下的跨 pane 公平性及完整延迟预算。
3. B／C：自动同步、单份在途画面与最新待构建描述、ACK 基线／epoch、行替换与有界 resync；目前 checkpoint 不是增量，直接 delta 仍拒绝。
4. D：准确最终源码的固定 psmux／ConPTY 完整包、更新／回退兼容、新旧 client、Windows CI 与 Windows Terminal 实体输入／IME／复制／最右侧滚动条，普通 shell 8 小时闲置及 Agent 退出对照。

普通默认 shell 无 Agent 的 Windows 纯闲置 timeout／FREE→LINK 仍未复现或证实根因；本轮不宣称现场冻结已修复。完整方案、生产启用及发布状态依旧由 ADR-0097 第9节门禁决定。
