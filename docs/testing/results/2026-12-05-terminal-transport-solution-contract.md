# 终端传输完整方案定案

2026-12-05；核对源码`57e65f134ac4695ca2da562138ca3ec38d0c85cf`，初始工作树干净。本轮用户要求根据ADR和成熟实践确定完备方案、形成ADR；仅更新设计及索引，保留现有updater、会话删除、紧凑帧、输入及提醒提交。不连接Windows、不访问用户会话／安装、不推送或发布。

## 决定

沿用[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)，新增第2.7节，更新第2.6节基线。唯一后端VT／history、认证单连接三类逻辑通道、有界记录／组装、checkpoint＋独立行delta、消费信用、独立期限与健康状态的方向不变，不新增竞争协议或依赖。

补齐的是实施验收合同：文字／键盘／粘贴／程序鼠标，resize／copy／滚动／选区／搜索，画面、宿主副作用，以及切换／删除各自的权威、顺序、结果和失败出口。输入写入与状态操作应用分别表达；旧格不能继续接管点击／拖选。事件消费不能靠画面ACK代证，uncertain不能借fallback重放。

明确保留原pane共享copy状态；每连接独立基线不意味着每View独立历史浏览。对所有受影响View同步新基线及混合client回归是本轮要求；改变共享copy产品语义需另作ADR。原UI排空只是原操作的观察屏障，不能代替完整有序终端命令或native隔离。

阶段顺序保持A资源账→B完整可交互checkpoint基础→C独立行delta→D整包和Windows验收。第9节原性能、流量、资源、8小时默认shell闲置标准保持；C收益不足可保留经完整验收的checkpoint基础。正常入口继续关闭，不把局部codec、独立pong、队列成功或Windows交叉构建提升为已完成产品。

## 一手来源与证据范围

本轮先通过Context7解析xterm.js，再查询`/xtermjs/xterm.js`；返回master索引，只用于查找消费回调，不升级已固定来源。重新读取下列一手入口成功：

- [xterm.js官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)区分write入队与数据处理，建议以消费反馈／水位传播反压。本项目采用消费信用，不照搬丢PTY字节或让单个慢View暂停共享PTY的策略。
- [WezTerm固定sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)及[tmux固定control.c](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)沿已归档审查支持按client追踪状态、变化和有序输出；不将它们的序号当本项目ACK，也不套用其队列容量。

iTerm2来源沿ADR第11节及[固定对照](2026-12-03-iterm-stream-and-tmux-comparison.md)，本轮未新增其运行或重新读取声明。各上游固定commit与许可证不变；只参考机制，不复制源码。本项目数值预算、阶段时钟、身份和发布门禁是独立决定。

## 当前差额与待验

`57e65f1`已加入可选native排空的UI回执屏障及有限进展槽；[该轮实际结果](2026-12-04-ui-native-input-drain.md)不在本轮重跑。完整有序命令、正式v2的Connection／Screen及UI接入、宿主副作用、整体资源／公平性、行delta与Windows整包仍待实施／验收。

用户Windows默认shell纯闲置及宿主滚动条共同迟缓没有本轮实机根因闭环；不能由compact瘦身、低流量或探测可用推断已修。故障矩阵要求原身份、首因、输入阶段、owner回收、其他client进展和用户反馈各自有证据。本轮产品／Windows执行测试均为0，不修改339条设计目录的执行状态。

## 本轮检查

实际检查：五份文档的1,043个相对链接目标存在，两个变更的ADR章节锚点已核对；`git diff --check`、`python3 -B tools/ci/check_source_limits.py`及`python3 -B tools/test_catalog.py check --generated`通过。目录保持339条设计用例（217 ready／122 needs_decision）；产品／Windows执行0条。仅作文档／仓库静态一致性，不作为产品、性能或Windows通过证明。Git提交由本轮本地文档提交承载，父提交为上述57e65f1，不改既有产品提交。
