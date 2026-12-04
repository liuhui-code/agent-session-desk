# ADR-0097：Go 独立收发与控制监督候选

基线`37bd6d7`，继续完整A～D目标。上一轮实际psmux服务已经把原reader／固定writer与Main capture等待拆开，Go只读API仍持互斥锁等待网络；本轮沿同一认证连接实现Go的固定读取、发送和监督循环。正常Dial／runtime profile／生产v2入口仍不切换，没有真实Windows连接、用户会话／安装或推送发布。不是完整v2／现场freeze验收。

## 真实链路与边界

[构造器](../../../internal/terminal/v2_view.go)仍沿原AUTH／BufReader／同decoder建立native bound与完整首屏，成功且取消检查后才启动三个固定循环。后续不再让API调用者直接读socket或持状态锁等待I/O：

```text
只读API → 63个普通control owner＋1个保留health owner
        → 有界FIFO → 唯一writer → 原认证socket
原socket → 唯一reader／持续decoder → request+binding+nonce／view校验
        → 响应完成＋原Write返回＋调用方消费 → 归还owner
固定监督循环 → 独立的queue／write／response／view／probe时钟
```

- [状态／准入](../../../internal/terminal/v2_dispatch.go)最多64个未退休owner，单control编码≤512B；排队、执行、完成但未消费均在额度内。FIFO入队与request ID分配在同一短锁中，网络I/O不在锁内。完成回应不代表原Write已返回；两者和消费都完成才回收owner。没有每帧／每键goroutine或无界等待列表。
- [writer](../../../internal/terminal/v2_dispatch_send.go)串行写出，不重放请求。排队未开始的取消可明确撤回，只影响原请求；开始后取消关闭原binding并保留首因，不假装确定未发送。写出、回应和view进展有独立时钟：早到结果／完整view不能清掉原Write的5s期限。API成功交付也等待原Write返回；成功返回后的caller context取消不会反过来关闭连接。移除每操作AfterFunc，取消由API等待与固定监督处理。
- [reader](../../../internal/terminal/v2_dispatch_receive.go)始终使用同decoder，严格按已开始的request、binding和nonce／checkpoint序列关联。排队但未开始的请求不能接管回应证据；geometry不匹配的旧epoch仍拒绝，旧owner只读不被修改。`NextPresentation`只允许Control／View，在header阶段拒绝未实现的Input／Event类型，不由通用codec存在推定协议支持。
- [持续记录读取](../../../internal/terminal/v2_stream_reader.go)普通idle不设screen deadline；已开始record保持5s无进展／10s单record，view从首片起保持30s逻辑期限。插入control或返回一次Next不重置view时钟。初次构造仍有独立阶段及caller context期限。完整慢sink／全部期限分型门禁仍待补，不把6s分片样本当30s实测。
- [健康监督](../../../internal/terminal/v2_control_health.go)在10s无有效control证据时发送一个ping；完整写出后5s未回应先suspect，再一次连续失败且无有效control证据才failed。queue／write失败独立处理，不伪报pong超时。不取整屏、不刷新metadata／attention，不推导Agent idle／waiting／ready，不自动重连、重启或应答。
- `ControlHealth`给出控制回应时间／计数、收到的view seq及binding终止首因；ready不是输入或宿主可见证明，failed的phase标明哪段终止。`HealthChanges`只合并状态变化，普通匹配pong不生成TUI重绘消息。`Probe`可与checkpoint并行，但同连接最多一个在途probe；遇到已有probe返回暂时的probe-pending，不能盲目再发。
- 只保留最近两个超时probe的id／nonce，匹配的迟到回应只认一次；无对应请求或错身份仍拒绝。匹配证据使用递增计数作判据，不因同一时钟tick漏掉有效control。关闭是终态，晚到回应不能重开binding。
- 关闭先撤权、唤醒所有等待者并中断I/O；退出循环后由唯一reader关闭decoder，丢弃半帧buffer。调用方已拿到的不可变view仍按原引用生命周期存在；没有Run／shell stop、数据库或外部Agent历史操作。

这是只读view／control候选；本轮未添加终端输入、native input_written声明、可靠event／消费credit或UI Session/Run／删除代次。未完成前不得广播完整base或默认启用。

## RED／GREEN与可执行证据

仅自有Unix backend／`/bin/sh`与公开合成net.Pipe，构造期context会在成功返回后取消以验证生命周期隔离。结构日志和冻结输入见[证据](2026-12-04-terminal-client-dispatcher-evidence/README.md)，无原始用户正文／输入或内容hash。

| 行为 | RED／验证 | 明确范围 |
| --- | --- | --- |
| Go控制不等Main | 旧串行API在实际Main900ms等待时Probe500ms超时；独立dispatcher约0.14～0.18ms返回，checkpoint随后正确完成 | 实际认证／原Main／native pane；单样本不是p95或Windows显示反馈 |
| 自动idle监督 | 初次实现未通过，诊断pong-mismatch：自动owner在出队时提前释放；修为完成／消费／原write退出才释放后，10s实际idle获得pong，view seq未变 | 不取屏、不续metadata；不是8h Windows闲置 |
| 两次probe失败 | 合成对端只接收不回应，约15s suspect、20s probe-timeout；两次ping，旧baseline仍可读 | 原TCP软件合同，不证明Agent或Windows liveness |
| control穿过半view | 80KiB以上合法合成宽度1组合字run拆成两片，中间pong先完成，原decoder随后继续同一个view | 不是瘦身／delta或用户终端正文 |
| 早结果与原Write竞态 | 控制结果及首片先于原Write返回；旧实现把已接管view时钟重设为5s而错误超时，修后6s片间间隔仍完成 | 证明独立时钟，不将合法片间空隙当新screen静默超时 |
| 原write owner与API完成 | 单元owner回归与真实受控Conn先RED：回应／消费先归还仍执行的write，或API提前成功；修后先保留owner，write返回后成功，随后取消caller context不关闭连接 | 不把响应接受升级为native输入／Agent执行 |
| 好回应不能遮住writer停滞 | 先RED：已匹配pong或已完成view使原Write时钟失效；独立writeUntil修后两类均5s finalize-timeout | 不因control／view成功冒称可继续发送；真实不可取消native输入仍是另一个门禁 |
| 同tick与未发送回应 | 同时刻有效control曾仍被记miss；改按匹配证据计数。两个variant的排队未发送请求曾能接管回应，补started门禁后拒绝且不变更结果／计数 | 单元状态合同，与实际peer／native证据分开 |
| 退出释放 | decoder关闭接口先编译RED，后验证半帧owner清空且不再读；原owner保持、旧scope、半header及兼容测试继续执行 | 引用／组装容量，不是OS RSS证明 |

## 固定后端、兼容与剩余门禁

Rust本轮未改。实际后端复用`37bd6d7`冻结的normal／service／900ms Main-delay／input-fault四份产物，及其169／170源成员manifest；身份／VT／capture没有由Go测试替身替换。固定psmux3.4.0／Alpha6源ZIP SHA256仍为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。旧frontend／runtime、同pane legacy、原输入／updater／删除／Markdown等合同保留。

最终785份Go源码／构建输入在完整检查前后摘要一致；普通与race各2664项通过、2项Windows条件skip，23个包通过、4个包无测试。两项skip为Windows启动环境／脚本边界、PATHEXT顺序；Windows build-tag排除的native用例也未执行。vet、模块校验、源码限制及目录检查通过；339项设计目录仍217 ready／122 needs_decision，目录工具没有执行产品或Windows测试。

Go Windows主程序交叉构建通过：27,095,040字节，SHA256 `110aea384b52c1e2f687a52894eb4b628fe16b365db6065a9d381da3dc0162fd`。后端Windows构建证据复用上一轮，不说成本轮重建或Windows执行。全部新改产品源≤500物理行，无依赖／SQLite／TOML／runtime profile升级。

49份结构归档共543,279字节，大小／SHA256清单逐项复核无差异；gzip完整性及敏感模式检查通过。清单不含README及自身。开发中间态RED、其小文件片段和最终冻结整树的验证分别保存；片段不是可单独替换当前整树的历史构建，不把接口编译失败当现场行为证据。

生产入口／完整base仍关闭。仍须：后端插入control共享view／ACK绝对期限的慢sink验证、可靠event／端到端消费credit、input schema／whole-operation／release／Win32及异步native结果、公平调度与全池预算、自动view推送／UI owner与本地代次、off-focus／共享copy、行delta及Windows全包／原生实体／8h／资源门禁。前述Go独立时钟不代替后端sender总限，已接受设计不等于实现全部完成。

普通Windows默认shell纯闲置和Agent退出后的现场根因仍开放；本轮没有连接Windows，也不宣称终端freeze／宿主滚动条已在现场修复。完整A～D目标不缩减，后续继续补齐实际协议和门禁。
