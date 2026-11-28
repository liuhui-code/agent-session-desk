# ADR-0076：显式有界屏幕／回滚范围读取

2026-11-28，已接受。用户确认沿用 WezTerm 式有界范围读取。细化 ADR-0003／0004／0013／0045；关联 FL-005／007／012／015、FR-04／06／09。不改变现有输入、存储和进程所有权。

## 决定

保留 `read [--lines N] SESSION_ID`：N 仍为 1–200，默认 60。现有后端从屏幕顶部上方 N 行开始，读到屏幕底部；它不是保证返回恰好 N 行，也不是增量消费。

新增 `read --start-line S --end-line E SESSION_ID`。第一版起止同时必填，不与显式 --lines 共用；均为十进制整数、两端包含。当前屏幕顶部为 0，负数向回滚历史定位；S／E 在 -2000..1999，S≤E，E-S+1≤2000。非法参数在创建 runtime／state 或调用后端前拒绝。只读取后端当时保留的内容，不启动持久输出采集。

范围通过单一原 Session／Run／pane 的 capture-pane -p -S S -E E 读取。捕获前后复验完整原发现记录与 pane 可验证性，已知改变则丢弃；没有 resize、输入、选中、切焦点或启动／停止。复验不能提供原子终端快照，持续输出／resize 仍可改变同一行号的含义。后端对超出已保留范围的行会按自身边界裁剪；不承诺恢复已淘汰历史或返回请求的精确行数。

每次输出仍最多 64 KiB，超过保留尾部并标 truncated=true；UTF-8 修复也标截断。返回物理文本行超过请求跨度则丢弃，不静默接受失效范围。truncated 表示文本防护截断／修复，不能证明历史范围完整；complete 始终 false。空文本是允许的快照，不代表没有新增事件或 Agent 完成。

CLI 响应增加可省略的 `requested_range: {start_line, end_line}`，仅在范围读取时出现；它是本次传给后端的坐标，不是实际捕获起止或可续读游标。顶层 start_line/end_line 继续以保存快照正文为基准，从 1 开始（末尾 LF 仍产生空末行），send --start-line/--end-line 继续引用这个局部范围。

Manager 使用可选 CaptureRange 能力，后端不支持则明确拒绝，不回退成另一范围。保存沿用现有 screen_snapshot 记录和轮转：每 Run 两份／全库 32 份，单文件 512 KiB；requested_range 不进入持久输出文件或消息来源。没有数据库／文件格式／依赖迁移，没有常驻连接、缓存、轮询、worker 或新进程。

## 成熟方案与本轮差异

- [WezTerm get-text](https://wezterm.org/cli/cli/get-text.html)：Pane 定位、屏幕／回滚行范围、默认快照而非消费游标。本轮第一版要求起止同时给出并增加防护边界；不照搬可任意扩大历史范围的接口。
- [tmux capture-pane 手册](https://github.com/tmux/tmux/blob/3.8/tmux.1)：-p 输出到 stdout，-S／-E 使用屏幕顶部为零及负数历史坐标。Context7 查询返回主干手册，随后直接核对固定 3.8 手册的 capture-pane 段；Windows 结果分别验证，不更新依赖。
- psmux 使用项目已有的固定正式／开发候选路径；本轮不修改或复制后端源码。现有本地候选 capture_active_pane_range 用于理解裁剪及物理行语义，真实执行与文件指纹另存，不将候选特性归入官方发行物。

## 验证与边界

按后端范围、Manager 保存、CLI 参数依次留存 RED→GREEN；补充参数极值、原身份变化、超字节／超行、默认兼容、独立快照及离线读取。实际 Windows 使用两个合成 CLI，覆盖历史／屏幕交界、无新输出重复读取、跨会话隔离、原输入计数和正常回收。结果见[实施报告](../testing/results/2026-11-28-bounded-range-read.md)。真实 Agent、完整桌面／IME、长期 RSS 与连续输出游标不在本轮接受范围；339 项设计目录保持独立。
