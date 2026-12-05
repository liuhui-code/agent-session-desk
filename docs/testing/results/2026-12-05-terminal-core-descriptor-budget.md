# ADR-0097：Core描述符与原worker退休预算

基线`f503b58`，保留接收预算、复制／yank、updater及删除成果。默认v2关闭；没有推送／发布／部署／Windows连接或用户会话操作。只改Go，复用已核对的f904942冻结Rust角色，不重复声称新runtime构建。

真实连接释放首帧后预算只有8,424B，低于Core＋decoder结构下界16,280B。增加Core常驻结构、binding、明确4096B bufio reader及其描述符／有界标识的保守报价，在分配前取得原8MiB租约；invalid options不构建Core，早期错误退出也归还。该报价不代表全部operation／outbox／channel或Go实际堆／RSS。

既有三个worker在启动前登记；原函数退出和defer清理后退休，done在退休后关闭。closed且worker全退、operation表全清才归还Core租约。原结果消费／写出退出继续各自完成；没有新增线程、worker、轮询或输入重放。Core.Close原本等worker，Connection.Close仍先撤权；WaitStopped只观察，不早退owner。

入口：[分配前报价与退休](../../../internal/terminal/v2_core_memory.go)、[构建入口](../../../internal/terminal/v2_view.go)、[operation退休](../../../internal/terminal/v2_dispatch.go)、[原reader](../../../internal/terminal/v2_dispatch_receive.go)、[原writer](../../../internal/terminal/v2_dispatch_send.go)、[原监督](../../../internal/terminal/v2_control_health.go)。

## 实际证据

| 记录 | 结果／边界 |
| --- | --- |
| 01／02／04 | 父版本真实连接报价不足RED；独立overlay先GREEN，再改为分配前构造GREEN。03只因移除仍被字段使用的bufio import编译失败，已修正保留 |
| 05 | Connection、copy／host、UI和关闭定向回归通过；该命令wirev2包没有匹配测试，不算额外执行 |
| 06／07 | 新夹具最初未等关闭生效，WaitStopped正确返回still-open；不是报价根因证据 |
| 08／09 | 增加明确socket-closed屏障后，父版本原Write未返回时Core报价已为0的RED；当前GREEN且race连续10次。早到pong不能结束原Write／调用者，最终预算归零 |

测试使用自有net.Pipe及原Go writer，未访问剪贴板、Windows或原生Agent。与父版本对照通过overlay固定，原I/O／typed错误与夹具时序分开。

## 最终门禁

完整普通／race各2,995项通过、2个Windows专用skip；顶层各1,264项通过，23个测试包／4个无测试包。普通193.911s、race206.127s、vet2.060s、module verify2.134s，均退出0；920个Go／module输入前后一致。source500、catalog generated及diff检查通过。

Windows amd64主程序与CLI／terminal／UI测试二进制交叉构建通过，未执行Windows。Rust累计patch与102个模块逐项匹配f904942，复用该提交的22个冻结原生角色，没有新Rust构建。原始失败、父版本RED、race10次GREEN、最终门禁和构建摘要见[有界归档](2026-12-05-terminal-core-descriptor-budget-evidence/README.md)。

## 剩余

该切片只补常驻Core／binding／reader，不宣称全部operation／outbox payload／channel、native buffers／overlay、Go堆／RSS／OS资源已计清。正常1／5会话、500×200、30分钟和输入分位数及共同饱和／公平性门禁仍须完成。copy pointer1024、policy限制、wheel／zoom、自动同步／C行delta和D完整Windows候选继续；Windows实体及8小时默认shell闲置未验收，未宣称现场freeze／timeout已修复。
