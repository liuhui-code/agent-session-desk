# ADR-0097：实际认证链上的stateful绑定与checkpoint服务候选

基线`61114ab`。继续完整A～D目标：本轮从独立schema／一次capture推进到同一原认证连接的实际有状态服务，**正常runtime仍不注册入口、不广播base、不切默认Dial／profile**。不连接Windows，不操作用户安装／会话，不推送发布。updater、删除、输入／键位和Markdown等既有合同保留。

## 实际调用链与所有权

固定psmux3.4.0 Alpha6 source ZIP SHA256仍为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。三个[服务模块](../../../tools/experiments/psmux-transport-v2/transport_endpoint.rs)、[socket模块](../../../tools/experiments/psmux-transport-v2/transport_endpoint_io.rs)、[Main RPC](../../../tools/experiments/psmux-transport-v2/transport_endpoint_rpc.rs)由正常prepare编译，但只有[测试注册工具](../../../tools/experiments/psmux-transport-v2/prepare_endpoint_fixture.py)在原AUTH校验成功后接入口。它不替换VT／scope／认证／服务逻辑，不添加产品开关。fixture中base位是既有schema的格式／互通选择，不是整套base可用声明。

```text
同一原AUTH / BufReader（保留预读binary）
  → 文本ACK → 有界control header / bind schema
  → 原Main：目标重验 / 原client登记 / native尺寸策略
  → 同捕获scope + metadata + 完整编码checkpoint
  → bound → checkpoint → 消费者显式view ACK
  → 同连接checkpoint请求 / native scope重验 / 新完整画面
```

- 原后端、实际QueuedPaneWriter和binding epochs沿既有真实身份来源；不是fixture的固定1/2/3身份。bound有效尺寸与首屏同次捕获，完整编码拒绝不先发bound。Main只做本地捕获／编码，不做socket I/O；OS随机仍在连接worker取。
- Rust控制接收buffer固定8KiB并预付共同池；先验kind／message ID再读body，无每消息buffer分配。Go[NextControl](../../../internal/terminal/wirev2/message.go)保留decoder历史并在payload分配前拒绝不允许的kind。物理／逻辑总限与no-progress分开，normal ACK后的idle无screen静默deadline。
- 单个view额度覆盖发送及未ACK；显式消费后才允许下一checkpoint，不把TCP接收当消费。request ID关联result及随后epoch／seq；尺寸／alternate／copy／offset变化在Main决定新epoch。仍是**完整checkpoint，不是delta**，也无主动推送，不能以闲置零流量代替性能目标。
- [Go连接API](../../../internal/terminal/v2_view.go)一次认证、同一decoder、严格bound与typed owner；本地重复ACK不双发，旧owner可独立保留为只读。Close在等串行owner前先中断I/O，禁止新工作但不释放调用者仍持有的画面。取消回调停止后交付前再验context，完整缓存body也不能复活已取消结果。
- View准入与legacy共用4个额度，保持到错误写出／socket shutdown及尚在Main的引用释放。关闭先撤权，不调用destroy-unattached、不重启或杀原shell；原client登记有序回收。绑定会参与尺寸策略，因此这不是passive preview，也没有Native输入或Agent readiness权限。
- `failed`只输出静态结构类别与数字，partial write不追加假定界。Go[安全映射](../../../internal/terminal/wirev2/endpoint_failure.go)只显示已知本地常量对映，未知peer label通用拒绝，不回显peer正文。控制schema与限制见[合同](../../TERMINAL_TRANSPORT_BINDING.md)。

## RED／GREEN与真实本地证据

只有测试自有的Unix backend／`/bin/sh`、公开合成VT与受控net.Pipe。没有真实Agent／Windows Terminal／剪贴板或用户正文；不记录原始私有输出、输入、凭据或终端数据hash。源码／构建摘要及结构日志另归档到[证据](2026-12-04-terminal-stateful-binding-evidence/README.md)。

| 行为 | 实际RED／修正 | 验证范围 |
| --- | --- | --- |
| 原AUTH后stateful bind与首屏 | 初次测试常量名误用属于编译夹具错误，保留；改正后旧固定runtime入口拒绝 | 同一真实AppState／native scope／同捕获bound+checkpoint；最初120列样本payload6696B，不作为性能基线 |
| 同连接ACK及第二checkpoint | 原服务只识别ACK，checkpoint请求得到拒绝 | 显式ACK→独立旧路径更新shell→request/result关联→同scope新seq实际画面；同decoder不重置 |
| 正常入口隔离 | 本轮完整base仍未实现 | 正常包probe仅compact、强行v2构造失败、无ghost View；fixture才接受测试入口 |
| 第五个View拒绝 | 拒绝在文本／binary切换前发了binary，Go丢失resource类别 | 改为切换前固定文本拒绝；4个原View仍可取屏，未提前释放存活socket额度 |
| variant字段白名单 | checkpoint的view_epoch=null曾被当成缺省接受 | 显式出现必须是整数，禁止字段含null也拒；不再产生下一capture |
| native writer替换 | 原Go把合法failed当未知checkpoint字段，丢失stale-scope类别 | 自有respawn后旧scope拒绝，新连接pane epoch／binding变、backend epoch不变；不是重连重放 |
| 末body取消 | 小样本因后续deadline调用先发现关闭而通过，未作为RED；扩大合法公开合成combining run使取消落在最后body Read，成功复现错误交付 | 停止callback后重验context，取消返回nil client/view；不是Windows取消证据 |
| normal idle与close | 6s超过原auth读超时及候选未ACK超时 | 已消费画面无新PTY输出后可再取屏；原PID／非export变量保留，关闭View后原shell仍可用。输入只用独立legacy对照，不称v2 input已实现 |
| native尺寸与兼容 | 同pane legacy请求200×60，服务请求120×32 | bound／首屏沿实际largest，非请求尺寸echo；legacy仍可输入，关闭服务不影响它 |
| 坏目标／credit／半帧 | 请求错误目标、未ACK便checkpoint、只写3B header后TCP半关闭 | 坏目标不attach／resize／发布首屏；错误只失败原连接；半header明确declared=24/read=3，与idle／EOF／超限区分，原shell仍可用 |
| 预读与admission | AUTH／selector／bind同一packet | 原BufReader预读binary不丢；Go control-phase拒绝大View只读24B且不分配payload，136B/op仅为分配回归测量 |

构建流程另发现共享Cargo target切换normal／fixture后返回了相同的错误缓存产物：命令exit 0，但实际bind入口测试失败。保留日志／两份相同摘要；改为隔离target、必要时仅清理任务自有package，独立fixture运行才通过。未把该现象无证据归咎于Cargo通用缺陷，也未以成功构建替代实际入口核验。一次null RED启动期间有不相关Go编辑，另保留冻结重跑的真正RED；最终验证源另行冻结。

## 交付与剩余门禁

最终冻结848个源码／构建输入，完整检查前后摘要相同。普通Go与race各2643项通过、2项Windows条件跳过，23个包通过、4个包无测试；Windows build-tag排除的用例不计为已执行。`go vet ./...`、`go mod verify`、源码行数与测试目录检查通过；目录仍339项设计用例（217 ready／122 needs_decision），不因目录生成而提升执行状态。Rust wire9项、memory82项、native56项通过，集合重叠，不能相加当独立覆盖；native包含自有Unix PTY。71份owned Rust源文件最大473行。

正常prepared166成员与manifest逐一匹配，service fixture166成员仅原connection注册入口不同，input-fault fixture167成员；Cargo.lock保持。正常／service／input-fault实际构建与运行分开验证，Go和正常psmux的Windows交叉构建通过。Go Windows初次链接曾因任务盘空间不足失败，保留原日志；清理确认已停用且产物已保留的自有缓存后复验通过，未跳过门禁。Windows仅cross-build，不能当原生／全包验收。

| 最终产物（不提交二进制） | 字节 | SHA256 |
| --- | ---: | --- |
| 本机正常psmux | 23,621,536 | `8147d1f151c516894c93b7e8f560118b0061b758cf508e7f1530557abb083d51` |
| 本机service注册fixture | 23,834,776 | `b034c291375b7804d4167c9938f4f05fa4e86f3e3b203bb376dc7cfe353839dc` |
| 本机input-fault fixture | 23,621,920 | `dac001355dbc6bb728ca05fcb859990e0bd20261faaef89593b3fd30fab34a50` |
| Windows正常psmux | 9,699,328 | `7cf1955890c8371c9cf2f1f596f3535d7f0ea5c184a5cd53a30b4687f52e2a1b` |
| Windows Go ASD | 27,095,040 | `96401d34c4f49536d56d144cec5806b69f4cc4dd56a03eda93fce5314f521bce` |

psmux版本输出为`tmux 3.4.0 / psmux 3.4.0 (unknown commit)`；版本文字不能替代上述源码与产物摘要。83份归档共625,751字节，大小／SHA256清单复核无差异，脱敏敏感模式检查未发现命中；清单不含自身与README。所有新改产品源文件≤500物理行；无新依赖、SQLite／TOML／runtime profile升级。正常与测试入口包须分别验证，不能给用户安装fixture包。

仍缺：生产认证端点注册与完整base能力、input schema／whole-operation／release／native结果、可靠event和消费credit、独立health与公平调度、自动推送／UI owner和本地Session/Run／删除代次、off-focus／共享copy完整投影、ACKed delta与完整Windows runtime／8h／资源／实体门禁。当前仅活动原pane，其他目标先拒绝，不临时切focus损坏另一pane的copy状态；不是通用多pane完成。

普通Windows默认shell纯闲置与Agent退出两条现场根因未由本轮闭合。6s Unix idle、136B/op和请求式少流量都不能推导Windows稳定性或80%增量收益。完整目标保持A～D，下一步继续实际dispatcher／服务补齐，不以内部codec或本候选替代全协议。
