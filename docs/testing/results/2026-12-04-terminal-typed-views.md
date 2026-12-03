# v2 typed视图：完整schema与新旧owner容量准入

2026-12-04，基线`822c15e`（产品源继承`d33766f`）。推进[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)阶段B，不缩减完整A—D目标。保留updater、删除及键盘／链接等既有提交；不连接Windows，不操作用户安装／会话，不推送发布。

## 实现与设计选择

[集中view合同](../../TERMINAL_TRANSPORT_VIEW.md)定义schema 1、checkpoint／delta完整头、三个绑定身份／Session／pane精确匹配、行格／copy／status／颜色／链接预算。Go不使用通用DOM，固定span和最多200行计划在分配前完成语法／类型／身份验证；packed颜色、flat run数组、wire字符串owner及单一转义arena按具体容量预付。新旧owner同时收费，最后引用释放才归还；无unsafe内存别名、额外worker或依赖。

新增`ViewDecoder`将完整逻辑view接入既有真实24B信封／组装器，先typed验证再返回owner；不再同时向调用者保留原Message.Data。失败清两组装槽并封闭decoder，已有完整owner保持只读。其他消息仅过原JSON结构预检，完整control/input/event schema、真实协商／认证绑定来源、UI引用接入、ACK/delta应用都**尚未完成**。成功不是输入或链接打开授权。

本轮Rust `view_probe.rs`独立写出公开的完整schema fixture，并调用既有Rust信封／分片模块。它不解码view、不连接PTY、不是实际psmux producer，未由prepare注册；两边不能因为合成互通而宣称已接通v2端点或Windows runtime。

身份兼容核对：`internal/backend/backend.go:33,264`当前只发现／创建`asd_<32hex Session>_<32hex Run>`后端键，和TUI可重命名的显示标题不同；canonical原文session键不影响该既有路径。Unicode键及转义别名的合成测试不代表产品放开现有发现范围。

## RED→GREEN与容量

1. 新API先沿现有通用`InspectJSON`，完整schema密集模型被报价拒绝，测试输出`FAIL … budget-limit (declared=2018629 read=1644636)`；改用私有typed规划后完整200行／每行160个run保持。公开JSON guard及其旧密集拒绝测试仍保留，2MiB／8MiB均未提高。
2. 增加16×4096B、含转义的明确链接回归，发现验证与arena填充共用了已耗尽的link计数，真实RED为`capacity-plan`；各次遍历独立重置计数后GREEN，满64KiB目标不丢失。
3. 拒绝第三份owner、保留／释放、关闭budget、并发引用／新owner、失败不损旧末帧、bad binding封闭、半记录不发布均通过。关闭预算的密集解码热身后只有1次Error分配，没有先创建typed行/run／raw字符串再拒绝。

macOS darwin/amd64、Go1.27.4；以下是**保留容量**，不是RSS，ABI由当前编译器Sizeof计量：

| 模型／阶段 | 实际值 |
| --- | --- |
| 原结构fixture，200×160 runs | 2,018,213B；前轮文档误算为2,050,213B，本轮按d33766f未变源码复算纠正，旧日志／源摘要不改 |
| 加入完整schema必填头 | 2,018,629B（增加416B），小于2,097,152B |
| 当前ABI的run／row大小 | 56B／32B |
| 一份密集owner | 3,817,381B |
| 两份密集owner | 7,634,762B，小于8MiB；第三份明确拒绝，额度不变 |
| Rust dense＋插入一条control的物理线上总量 | 2,019,412B；含view物理信封及控制记录，不冒充纯JSON长度 |
| Rust Unicode／delta线上总量 | 644／647B；语义／颜色／链接与独立期望一致 |

typed容量包含raw字符串、owner、row/run/highlight数组和两份escaped解码字节；Go allocator size class、GC、栈及原有record组装buffer另列，不宣称进程硬内存上限。借用值必须在owner引用内使用；实际UI投影／缓存的生命周期与资源门槛尚待端点接入后验收。

## 语义与性能边界

针对性回归覆盖完整必填／白名单／类型、uint溢出、身份／epoch／Session／pane不符、非法尺寸／cursor／baseline、空行／行数、越宽／零宽非空／控制字符、index/RGB颜色、UL、Unicode代理对／组合字、明确链接预算及无效目标不回退、native右边界待wrap、copy选区／搜索highlight／UTF8提示byte边界、resize旧caret隐藏、delta行唯一及base内部合法性。没有执行URI／host clipboard／输入或attention副作用。

独立Rust实际进程输出四种fixture（dense、Unicode、delta、bad binding），Go实际记录读取／组装／typed解码；dense首片后的control先完成，坏身份不返回owner。Go合成流另测失败后不再读新记录、旧完整owner不损坏、半view期间坏control清理。Rust7个合同测试通过（含原codec6项）；这不是两个完整schema decoder交叉验证，更不是原生ConPTY输入测试。

独占基准每组3轮、benchtime=1s、Intel i7-9750H macOS：密集完整解码原45.49—46.03ms/op，移除无转义时无用的arena填充遍历后39.86—40.20ms/op，4 allocs/op、约3,824,352B/op；小模型约7.7—8.4µs/op、6 allocs/op、1056B/op。B/op包含分配器舍入，不能与容量／RSS混用。早先与fuzz并行的短基准明显受竞争影响，单独保留，不作为性能比较依据。

该基准不含socket、UI、host或Agent回显；未提供输入延迟分位数，也不替代ADR的五轮／千次或Windows实体预算。密集checkpoint仍有约40ms CPU工作，尚不能把它用于100Hz整屏链路；实际行delta和ACK／credit仍是后续必需阶段。本轮没有靠丢源PTY字节或增大队列换取收益。

最终源2秒fuzz实际148,091次、32个新interesting，0失败（墙钟约3秒）；初次3秒fuzz与58个baseline另保留，不相加为稳定性时长。

## 检查、构建与失败保留

最终产品源的普通全量与完整race均exit0，各2501项含子项pass、2个明确Windows测试skip（`TestWindowsLaunchEnvironmentAndScriptBoundary`、`TestWindowsCommandPATHEXTOrderAndMissingPATH`）；4个无测试文件的package skip不是用例。随后仅添加元数据边界测试、未改产品源，整个wire包再次race通过256项含子项、0fail/skip，vet及Windows wire测试程序重新构建通过。两轮测试源码／计数范围分别保留，不拼成一轮全量结果。全库vet、module verify、Windows x64 wire测试程序与App交叉构建通过；Rust同源std-only peer的MSVC release交叉构建1.29秒通过，没有运行Windows程序。

首轮ordinary/race在默认沙箱内失败：本地`httptest`／握手探针明确`bind: operation not permitted`，隔离后端启动被拒／杀死。均等原句柄确认exit1后，普通全量以允许本地回环／隔离子进程的权限同源复验exit0；race独立复验，不改失败用例或降低门槛。初次Rust测试harness遗漏wire测试模块，编译拒绝；补复制既有模块后7项通过，不当作产品缺陷。原失败记录和竞争基准不覆盖。

全量轮27个相关源文件摘要与实际Go源／冻结Rust peer核对；元数据补充测试后最终28个，前27个字节未变。App依赖图仍不含wirev2；当前交叉构建App不能作为该解码已经产品启用的证据。既有psmux native候选字节未改，本轮完整backend回归仍走原协议。source limits、catalog339及相对文档链接／diff检查在提交前独立记录；catalog工具执行产品测试0条。

最终文档检查1224个相对链接均存在、`git diff --check`／source limits／catalog通过；所有owned Rust模块≤500行，新增产品Go源最长237物理行（修改的JSON guard也≤500）。Go和Rust作业均确认终态后才归档，没有用观察超时推断进程停止。

构建摘要见[证据](2026-12-04-terminal-typed-views-evidence/README.md)：Rust native peer468,576B；Windows peer141,824B；Go Windows wire测试程序的全量轮与最终补充轮分别记录；App27,095,040B。没有新profile、全包、SQLite/TOML迁移或部署，不能冒充完整新runtime验收。

## 剩余完整目标

A2源格式／cache／overlay／其他队列及峰值记账继续；B须完成实际能力协商、认证bind与本地Run／删除代次、Rust生产编码、其他消息schema、单次输入回执、可靠事件／消费credit、公平调度和独立健康；C须完成ACKed行delta的原子应用与checkpoint对照／恢复；D须完整Windows包及原生普通shell8小时闲置、Agent返回、IME／粘贴／选择、最右侧宿主滚动条、资源及更新回退验证。

STAB-014/018/020不关闭。当前没有依赖Windows才能进行的整体阻塞，仍可继续B实际端点与A2完整计费；本轮不宣称现场timeout／freeze已修复或完整目标完成。
