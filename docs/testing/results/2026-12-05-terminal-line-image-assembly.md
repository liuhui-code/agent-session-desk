# ADR-0097 C：行增量的独立完整画面组装

基线 `37c40e6f`，继续保留 updater、删除、复制、键盘与既有传输成果。本轮只实现数据层构件，**未接入真实 delta 发送／主接收状态机／Connection／UI，未公布 line-delta 能力**。不是整个 C 完成、Windows 闲置故障修复或生产启用。

文件按任务开始日命名；最终完整门禁跨本地午夜，原始 JSONL 保留 2026-12-05／12-06 的实际时间。

## 实现与决定

见 [ADR-0097 §5.3](../../adr/0097-bounded-terminal-transport-and-independent-health.md#53-独立完整画面组装c-接收端前置) 和 [合同／状态矩阵](../../TERMINAL_TRANSPORT_DELTA.md)。新增 Go `wirev2.ApplyLineDelta`，按准确 scope／base_seq／epoch／坐标空间生成独立完整 DecodedView，保持旧 owner 不变，不持有祖先链。metadata 来自本次 delta，未携带的 prompt／selection／highlight 清除。API 不赋予协商、ACK、Session/Run／删除或恢复权限。

固定工作区、完整组合 raw 与 typed arena 同时计入原预算；先完整计长再分配，组合仍受 2MiB／有效链接 64KiB限制，任何失败保留原画面。为减少新增 parser 复杂度，复用现有严格完整 decoder；这一步仍扫描和构造完整 JSON，**不宣称减少 CPU、分配或真实链路流量**。

真实回归发现：原画面中因链接预算已屏蔽的显式 OSC8 目标，如果直接沿 raw runs 再解码，其他行删除后会重新成为可点击链接。实现保留原 HasLink／空目标标记，将这类 raw link 规范为显式空目标；不激活旧目标、不退回显示文字。合并后有效链接超限则拒绝整个更新，不静默丢弃原合法链接。

## RED／GREEN 和证据范围

原根 `/private/tmp/asd-v2-line-assembly-20261205`；压缩记录见[索引](2026-12-05-terminal-line-image-assembly-evidence/README.md)。均为公开合成帧／结构元数据，不访问用户终端或文件，不调用剪贴板或编辑器。

| 记录 | 结果与边界 |
| --- | --- |
| 01／02 → 03 | 01 同时有暂未使用 import 的夹具错误；移除后 02 只有缺少 ApplyLineDelta 的编译 RED。03 独立完整 owner GREEN，原 base／delta 释放后 Unicode／OSC8／状态仍保持 |
| 04 → 06 | 首次实现只重用完整 decoder：组合后的链接超过预算会按旧单屏规则屏蔽，未拒绝整次合并，实际回归失败；新增组合前有效链接总量准入后 GREEN |
| 05 → 06／08 | 真实 RED：删除前一行后，未变行被屏蔽的 link 重新激活；保留显式空目标后 GREEN |
| 07／08 | 精确 base 缺口、epoch、resize、alternate、copy／页原点变化与误传 checkpoint 拒绝；容量不足不修改原画面，释放压力后仍可组装；跨 binding／预算隔离、结束 owner 拒绝 |
| 08 | 1001 次更新、按次释放旧 owner，存活逻辑量不随祖先数累积；最后归零。这是 owner／逻辑额度证据，不是堆／RSS／30 分钟资源验收 |
| 08 | 500×200 合成完整帧跨 64KiB 物理片段，checkpoint JSON 115429B、单行 delta JSON 1257B；组装时同时保留完整／delta／新完整及 decoder 共 277571B 逻辑量。原500列行与250个全宽汉字行分别验证；不是后端实际发送量、吞吐或 Windows 显示延迟 |
| 08 | 截断后继物理记录不产生 partial view；旧完整画面 seq 保留，关闭后额度归零。无事件回放、自动重连或 shell 重启 |

上述不把合成 JSON 字节差当作生产增量瘦身。原后端仍发完整 checkpoint，原 Connection 继续拒绝 delta；尚需真实已 ACK 基线、成本选择、一次在途、重复／旧 seq、有限 resync 与 UI 授权整链验收。

## 完整门禁、环境中断与补验

10 原始 runner 的普通 262.353s／race 303.930s 均退出0，各3100 pass／2个Windows条件skip，1335顶层pass，23个测试包通过、4个无测试包。不把两轮相加。skip仍是两个Windows命令解析专用测试，未以交叉构建代替执行。

随后同一 runner 在 vet 处退出1：旧临时 Go 目录找不到 `context`／`fmt` 等标准库，基础env.sh也缺失。只读检查确认 `src/context` 目录为空；仍存在的5个Go／asm／compile／link／vet文件有完整摘要。目录mtime为本地午夜，但**文件消失原因未确定**，不归因产品、Windows或某个清理程序。原失败日志保留，不把该 runner 写成完整退出0。

从Go官方分发元数据固定恢复同一Go1.27.4 darwin/amd64：归档71756705B、SHA256 `2b799377704ef12db39bd254995d5c348c9cc8d86562ca817724390e56c38f43`。最初未跟随跳转的76B响应被大小门禁拒绝；之后顺序下载在239.178s超时，保留26878162B部分文件，未解压使用。4个有界Range请求核对各自206／Content-Range，组合完整大小及官方摘要通过后才解压到本轮新目录。保留的5个旧可执行工具全部与官方新副本逐字节一致；未覆盖旧目录或用户安装。

恢复后18单独vet退出0；20模块校验2.858s通过，行增量组装专项race复验25.557s退出0（包执行7.451s）。产品源码未变。964个Go/module输入和34个冻结native角色的before／after逐项一致，after为环境恢复后的显式核对；原runner因vet失败未生成after，未伪称它执行到了最后。全部要求检查至此分别完成，失败和补验范围不合并伪造。

11四个Go Windows目标构建通过，manifest保留各大小／摘要；asd.exe27520512B，SHA256 `4836598aa082f5cca5b3f78f97e50d436c4c5dd505b85213dfe9bfc4c9543f0c`。交叉构建发生在临时目录缺失前、源指纹未变，不是Windows运行。14再次核对110个Rust模块／patch与37c40e6f准备源相同，复用此前正常Windows后端构建，不重复称新编译。

源码500行、catalog339设计结构与diff检查通过；两个新增产品Go文件分别125／57物理行，测试独立423行。21精确27个去重native角色路径只读审计0匹配，没有读取argv或执行清理，不是完整OS子进程／Windows身份验收。catalog未执行产品测试，339设计状态不提升。

## 来源、构建与剩余项

沿 ADR-0097 固定 iTerm2／tmux 原理独立实现，没有复制上游代码或改依赖。本轮 Rust／runtime 内容完全复用 `37c40e6f` 的110模块及已冻结产物，不能称为本轮重新构建；Go 构建与本轮全量门禁单列。不连接 Windows、不推送或发布、不操作用户安装／会话。

完整 A/B 资源／公平性仍开放；C 当前仅组装构件；D Windows 输入、ConPTY、宿主滚动条、两个独立8小时闲置场景与 portable runtime／更新回退均待验。生产默认及能力公布继续关闭。
