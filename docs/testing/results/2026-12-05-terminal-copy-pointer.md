# ADR-0097：真实copy pointer、接收与control进展

基线98d3d40，保留0188bcb及此前updater／删除／紧凑帧／键盘提交。Windows离线，不操作用户会话／安装／真实剪贴板，不推送／发布。**这是显式隔离候选，不是完整ADR-0097或Windows／生产启用验收。**

## 接入与已证实行为

- 原Main在down／live drag-begin前预留原Source未来yank、选区临时提取、Context及protected Main；真实up接管，复用原copy helper，不调用PTY／Win32 program mouse。原scope／G／手势自己的authority逐次复核；新view不重授权peer ABA后的旧up。
- Go未来4096B帧、descriptor／signal和origin先付费，up不抢普通额度；generic CopyStateCommand不能绕过。Backend显式候选按实际offer选择，Connection共用当前Session／Run／本地及删除代次、ACK／input gate；UI保持FIFO／motion seal。旧runtime不能借静态接口取得能力，copy接口不能误授权program fallback。
- 暴露出两个可重复缺口：普通Go预算满时，**已确认原生up之后**的10,487B事件在body读前失败；控制已有保留槽但1824B descriptor仍借普通池，双满时失败。现在在原8MiB内划出一次性1MiB可靠接收窗口（订阅之前）及构造时16KiB四类control进展窗口，限额不提高。正文按实际声明创建，窗口本身没有同等大小的预分配buffer；不是RSS数值。
- 父预留覆盖原reader和全部存活子owner，关闭／早到结果不能提前归还。program／yank都受原64项／256KiB、严格schema／scope／origin及host claim／physical Write／consume保护。

## 实际证据

临时根`/private/tmp/asd-v2-copy-pointer-20261205`；原始日志／脚本／清单归档见[证据](2026-12-05-terminal-copy-pointer-evidence/README.md)。

| 记录 | 结果与范围 |
| --- | --- |
| 01 | 新专用API不存在的编译RED，不称历史产品缺陷 |
| 04／06 | 当前产品Rust实际构建后，真实Unix PTY／Main的down、drag、up得到原request的一条yank；内存消费为Rejected，不写宿主 |
| 05 | 初次Go轻量检查连带运行原生fixture，sandbox loopback不可用，10s命令结束；不是产品RED，后续隔离运行单列 |
| 07–10 | 既有UI／copy子集；新增copy接口误当legacy program能力的09 RED，修正后10三项race GREEN，包括真实Go编码／合成peer与删除撤权；不算native TUI／Windows |
| 08／12／16 | 真实Connection／原Main／scope，Claim只能一次，实际内存host Write一次并完成consume；原shell保留。peer cursor ABA后同一可见选区＋新checkpoint仍拒绝旧up，原连接可刷新继续；现有copy与live drag-begin均通过 |
| 11／15 | 实际本地准入代码，在控制的receipt状态下保留29个普通owner＋press、填满origin与8MiB额度，真实up专用帧／slot可接管；无socket／native Main，不能当端到端饱和 |
| 13 | 实际Backend候选选择pointer、原Session／Run、空click无yank；正常selector仍legacy。强制psmux适配器及Unix路径镜像仅作fixture，不是Windows路径证据 |
| 14／16 | 64个真实source事件未消费时，press前native-capacity，copy cursor未改变；消费后新gesture正常。空click不产生host副作用，原stream未关闭 |
| 19／21 | 191×69、>7KiB选择及Go普通8MiB逻辑满，19 RED为`message budget-limit declared=10487 read=0`；预付raw／typed接收窗口后21 GREEN |
| 22／33 | wire层：原Root满仍接收最大64KiB文本；接近256KiB／64项加一个最大准入候选可解码后让队列另拒绝；初始化／关闭race及最后owner退休；不授权第65项或host |
| 25／32 | 仅fixture绕过原up Context预付，32MiB native与8MiB Go双满必然RED；32保存armed／release-admit均33,554,432B及closed结构元数据，旧程序／shell不被重启 |
| 28／30 | 28进一步RED定位control descriptor仍申请普通池（1824B）；16KiB进展池后30 GREEN，armed／release-admit均33,554,432B，consume时32,991,808B（未用预留已正常归还），原限额不变 |
| 31 | Root普通额度持续满，实际ACK和真实10秒automatic health可前进；普通手工Probe不能借保留额度，最终owner退出后归零。四个owner报价在16KiB内另有断言 |
| 36 | 最终copy／UI wire、原program／keyboard yank Tea输出去重回归；Go实际线路、native与synthetic范围不相加成同一实机场景 |

Native压力是显式fixture持有逻辑Lease，并在原Main真实up准入点补齐至原32MiB；不是占用同样大的OS内存。Go压力同样只填原token池。原生capture/yank释放多余预留后数字下降是正常退休，不能说全过程一直32MiB。普通输入、事件、控制和host均未提高既有限额；原体感、CPU公平性、堆／RSS与OS资源另验。

## 最终门禁与来源

- 普通／race各3023 pass、2个Windows专用skip，1290个顶层pass；23个测试包通过，4个无测试包。普通220.728s、race228.803s；vet1.651s、module verify2.031s均退出0。
- 原37脚本在四条检查全通过并完成940个Go／module前后指纹比对后，因收尾`after_`拼写错误退出1。保留失败原文，单独`finish_checks.py`核对30个native角色前后摘要不变、107个owned Rust模块及patch匹配，未重跑检查冒充原脚本成功。
- 四个Go Windows目标构建通过；正常未注册Rust Windows release构建4m12s，冻结产物9,892,864B，SHA256 `8892973cc19542d18f8fd19dd5660ade636f8123a7b2d55ea1d0af3ecbdca6c6`。仅交叉构建，不是Windows执行。候选1之后fixture脚本只增加压力夹具分支与manifest标记；正常产品模块与源码清单逐一核对不变。
- 产品源码限制、catalog生成检查和diff检查通过。各冻结本地fixture及Go Windows产物摘要在归档`artifact-hashes.json`；测试fixture开启1024不等于正常runtime启用。

源archive沿固定SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock不改，owned模块和源码前后指纹另存。任何交叉构建都不等于Windows执行。

## 尚未完成

- 无后继命令的纯UI取消仍有界持有native预留直到后续有序命令或close，显式cancel需补齐；不合成up／yank。
- 通用wheel仍为明确拒绝，copy clipboard-off／external command／binding的保守policy仍待收窄，不能宣告完整B交互。
- 完整公平性、Main／parser停滞、1／5会话与500×200／慢sink／30分钟物理资源预算尚未验收。按操作checkpoint的往返仍未被自动同步／行delta替换；C／D继续。
- Windows真实输入／复制、ConPTY／宿主渲染、8h普通shell纯闲置、Agent退出及完整portable新旧runtime／回退均待验。不能把本地新复现的额度分支当成用户Windows纯闲置freeze的现场根因。

正常runtime的1024支持mask／注册和默认v2均关闭；没有改用户Windows或发布状态。
