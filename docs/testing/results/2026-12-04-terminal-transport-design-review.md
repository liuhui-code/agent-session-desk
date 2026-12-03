# 终端传输方案完整性复核

2026-12-04，基线 `5a4d1a4`。用户要求依据ADR及业界实践确定完整方案；本轮只完善[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)，保留已有产品、updater及删除修复，不连接Windows、不操作用户安装／会话、不推送／发布。

## 复核结论

延续后端唯一VT/history权威、单认证连接三类有界逻辑通道、checkpoint后行delta、ACK／消费credit、分阶段期限与独立健康证据。新增第2.1节把timeout、超限、冻结、状态跳变和事件丢失逐项对应到可观察阶段；第6节明确首个终止原因锁存，不得被后续好画面覆盖，有限写出后仅关闭失败连接。

实施顺序固定为正确性／预算→实际v2基础→行delta→完整runtime验收。基础能力必须整体通过才公布，codec互通不替代实际端点；checkpoint-only是已验收后可保留的路径，协议损坏不能用静默降级掩盖。原生copy状态仍属于pane，并不因连接同步独立就变为每client独立。

## 来源及证据范围

本轮重新读取[xterm.js官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)：生产快于消费可导致迟缓，消费回调及高低水位用于传播反压；这里借鉴消费预算，不采用丢弃PTY字节的保护策略。重新打开[固定WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)；详细源码判断沿[既有固定源码审查](2026-12-03-copy-frame-forwarding-review.md)，本轮未新增运行结论。

本轮web读取固定tmux control.c失败，未计为重新核验成功；tmux与iTerm2机制仍以ADR第11节及前轮归档SHA源码为依据。没有迁入任何上游代码，不改变依赖和许可证。

## 验证与未完成

本轮为文档走查，检查相对链接、补充段落及派生目录一致性；不重跑全量产品测试，不将历史测试计为本轮通过。性能和Windows目标沿ADR第9节，实际完成状态沿[实施矩阵](2026-12-03-terminal-transport-implementation.md)。

实际检查：`git diff --check`通过；两份方案文档的21个相对链接均存在；`check_source_limits.py`通过；`test_catalog.py check --generated`通过（339条设计用例，执行产品测试0条）。

完整v2端点／事件／credit、行delta和Windows完整包／实体交互／8小时资源验收仍未完成。Windows普通默认shell纯闲置故障没有现场根因闭环，本轮未宣称修复。

## 当前源码后的设计冻结复核

以干净的 `d33766f` 再核对实际实施矩阵与协议合同。ADR新增第2.2节，将安全性、活性、容量、兼容性、诊断五项并列为交付条件；明确控制pong、native写入、画面应用与TUI写出不可互相代证。线上2MiB与typed保留8MiB分开验收，当前JSON粗报价的密集模型误拒风险须在阶段B校准，不抬限或把粗报价冒充真实容量。

再次打开xterm.js官方flowcontrol及ADR固定WezTerm sessionhandler成功；固定tmux control.c的web读取仍失败，沿既有归档证据，不追加上游运行结论。没有新建协议分支或复制上游代码。本次仅完善设计文档；不运行产品测试、不连接Windows、不推送／发布，已有产品与updater／删除提交保持。

本次文档检查：四份改动文档的881个相对链接均存在，source limits与catalog `check --generated`通过（339设计用例，产品测试执行0条）；`git diff --check`通过。历史产品／原生结果不计为本次执行。
