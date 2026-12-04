# ADR-0097：原连接输入所有权与同步失败隔离

基线`76582c0`，产品代码基线`9f17429`。继续完整A～D目标，本轮实现实际输入dispatcher的前置隔离，不以内部模块代替正式v2端点。Windows离线，不连接或修改用户会话／安装，不推送发布。

## 已确认的分支与修改

固定psmux3.4.0 source ZIP仍为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。上一prepared的`src/server/mod.rs:4000–4050,4312`中，五类请求的handler使用`?`；另一方面，`src/input.rs`许多write／flush用`let _`或布尔结果忽略失败。两条路径须分别验证：不能把常见enqueue失败都描述成backend退出，也不能因未退出就认为输入有效。这些是源码及故障注入结论，不是Windows timeout／纯闲置现场根因。

- [input_operation](../../../tools/experiments/psmux-transport-v2/input_operation.rs)把原SendText／SendKey／SendPaste／SendBytes／SendKeys整理到一个dispatcher，保留原编码、copy模式、stamp／dirty／echo及Windows控制台分支。该部分沿固定psmux MIT代码，保留原许可；没有更换键位、重复ETX或新增广播中断。
- [input_observation](../../../tools/experiments/psmux-transport-v2/input_observation.rs)用每dispatch一个固定TLS槽，记录首个静态phase／ErrorKind；同步调用被旧`let _`／布尔结果吞掉时仍可见。槽在返回／unwind后清除，不跨线程归因、不存错误正文。**不是异步native完成回执，也不能证明Win32 bool调用成功。**
- [input_origin](../../../tools/experiments/psmux-transport-v2/input_origin.rs)及[input_request](../../../tools/experiments/psmux-transport-v2/input_request.rs)将原连接owner、原TempTarget和准入额度随请求保留到执行终结。PERSISTENT连接每owner最多64个待执行节点，3s队列年龄；正文capacity、Request／目标名及owner固定存储先计费，共享原8MiB client份额及32MiB池。四种终止记录预留，池满也不先分配错误正文。
- `TargetedSender`在原reader完成目标校验后接管；Main重新应用原目标并检查owner，失败只锁存到原View槽，原backend主循环继续。硬失败后的owner不执行后续排队输入，共享View的已知终止也在writer关闭／槽释放前保留撤权；正常v1关闭保持既有已接管输入排空语义。
- native已知首因先于之后的容量拒绝：`State.refuse`返回其已选择的静态stage/kind，原queue把它记录到同步观察槽；不再先填Admission而遮住旧PipeWrite。
- Go只识别四个精确`ASD-VIEW-ERROR input-*`记录，撤销输入并给出安全阶段说明；带额外私有后缀拒绝为无效记录。终止错误沿原slot／writer的有限写出和关闭规则，不回退猜新协议。

64节点／8MiB是这段legacy ingress的候选防御包络，**不是协议32 request／256KiB、release保留或whole-operation预留**。上游read_line／解析分配、旧无追踪native mpsc及控制节点、mouse／scroll、one-shot／CONTROL结果语义和全部额外内存尚未闭合。native异步故障仍须正式v2 dispatcher接原凭据并投递；本轮仅同步observer不会主动扫描native线程。

此处原目标仍是legacy验证后的TempTarget，不把pane数字、origin指针或诊断scope当成新Run授权；真实native epoch、客户端本地Session/Run／删除代次及全部输入类别必须在正式v2绑定链联合校验。旧未跟踪路径也没有因此获得native写入成功证据。

## RED／GREEN证据

只用隔离自有backend／Unix shell与公开合成字符串，不启动Agent、不读用户正文、不调用系统剪贴板。测试故障fixture不进入正常prepare MODULES、runtime profile或用户环境；它在固定send seam造成一次真实mpsc SendError，保留原sender／receiver／inner；另一模式在原handler入口返回单次受控BrokenPipe。fixture源码、prepared基线及实际构建指纹分别归档。

| 行为 | RED | 最终验收范围 |
| --- | --- | --- |
| 被吞的enqueue错误返回原连接 | 旧实际queue的SendBytes路径3s内没有返回input错误；原shell未被该错误自动结束 | 实际Go adapter／原认证连接／dispatcher／queue的六种入口通过 |
| handler错误不结束整个backend | 修复前`send-text`受控handler失败，原连接没有input分类；原backend的只读list-panes探针失败，cleanup也已无法kill-session | 同一原pane的mixed legacy peer可继续输入，原PID与非export变量保留；不将旧probe失败单独写成shell进程死亡证据 |
| native首因传递到原连接观察层 | 54 pass／1 fail：原ticket保留PipeWrite，但新observer得到Admission/WouldBlock | 选择同一首因后55项native合同通过，包括原真实Unix PTY测试；不是Windows调用成功证明 |
| writer关闭不丢硬失败权限 | 77 pass／1 fail：共享slot已失败，关闭后排队owner仍允许执行 | 保留共享终止决定；正常关闭排空回归与硬失败撤权同时通过 |
| reader关闭不吞资源拒绝 | 首次全Go中原只读突发用例失败；抽取实际writer关闭前分支，80 pass／1 fail，closed＋已知reply拒绝输出为空 | 拒绝先发布、writer先处理已知失败再判断关闭；确定性分支及最终memory合同81项通过 |
| Go错误类别与脱敏 | 四个新精确记录未被旧decoder接受；旧类别通过 | 新记录及附加私有后缀拒绝回归通过 |

完整入口表为SendBytes（Go SendText）、SendKeys named、SendPaste（Go Paste）、原send-text、原send-key及用`--`绕开literal coalescing的SendKeys literal；分别注入enqueue／handler，共12组。每组均验证失败owner后续Enter被拒、旧owner提交的合成变量赋值没有进入shell、另一client仍取得原shell反馈；IPC write成功不等于Agent接受。纯内存owner测试另验证64节点、满池终止报告、原owner/Admission存储最后释放、3s过期、首因只发一次、线程／unwind隔离。

首次handler RED运行因保存的旧二进制缺执行位而失败，属于夹具准备错误；只修正私有副本执行位，保留原日志，随后才取得上述行为RED。未忽略该错误或把它记为产品复现。

首次全Go的只读突发断言未改。修复后该实际后端用例连续三次通过；这三次实际读完16,384条短回复，未触发拒绝，故不能仅用它们证明拒绝分支。`check_memory.py`从固定prepared connection直接抽取writer prelude执行，另外强制closed＋已知reply拒绝、较早View首因以及正常关闭三种状态；不复制另一份关闭顺序实现，也不将这个内存分支测试当Windows socket现场。相应RED／GREEN源片段和SHA分别保留。

## 交付与仍需推进

累计补丁从原compact baseline重建156成员，Cargo.lock未变；fixture另加一个测试模块。最终正常／故障二进制与Windows构建、ordinary／race、静态检查及源码冻结结果以[结构证据](2026-12-04-terminal-input-origin-evidence/README.md)为准。memory与native包含重复基础模块，不能相加作为独立覆盖；Windows cross-build不算原生执行。

最终正常native bin及Windows psmux bin、Go Windows ASD均已构建；psmux版本输出仍为3.4.0／unknown commit，精确构建身份以完整source manifest及产物摘要为准。Windows最终构建交付使用的psmux bin；先前全别名构建属于中间源，不能宣称最终pmux/tmux已重建。未创建新bundle／runtime profile，无SQLite或TOML迁移；原updater跨runtime／回退合同不变。

最终Go普通／race各2,627 pass、2 Windows条件skip，23测试包pass、另4包无测试；已启用所有既有wire／JSON／view／handshake peer、实际正常／fault后端及新旧回退环境。vet、go mod verify、Go Windows build通过；760个Go输入与这些检查时一致。最终普通／race前后834个源／构建输入完全相同，156个prepared成员与manifest一致，Cargo.lock保持。原始初轮全Go失败2,626 pass／1 fail与最终通过分别保留。

68份owned Rust文件最大473物理行，产品source limits、catalog、diff检查通过；8份文档1115个相对链接目标存在。TC-SEND-015只补设计步骤，原ID／M3／designed/not_run及339条目录基线不变。80份归档证据大小／SHA256自检一致，日志敏感凭据／签名参数模式未发现；文档／catalog不构成Windows或全协议执行。

| 最终隔离产物 | B | SHA256 |
| --- | ---: | --- |
| native psmux | 23,593,200 | `132322de8d8eb477fb54189219bdc4747c3218d670be7182690b86d83460d480` |
| Windows psmux | 9,684,992 | `a3a7cb79942b926d6044804168a2372375bd0e9443eb20601539f49a4bc8d806` |
| Windows Go ASD | 27,096,064 | `051633ae0bb16e19ddac8df39f20c5eab87319ca5c6ac14b66dfe9f8064ca64d` |

后续仍是同一ADR实际v2认证bind／完整input schema与whole-operation／release／native结果、可靠事件和消费credit、独立health，然后行delta与完整runtime门禁。默认入口未广播v2、未换runtime profile。Windows普通shell无Agent闲置、Agent退出回原shell、控制台记录／paste以及8h资源／实体反馈均仍待验；不宣称LINK／freeze现场已修复。
