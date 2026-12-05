# ADR-0097：真实端点90个结果owner与进展保留

基线`3a87a5b`，只新增测试／说明，不改变产品行为、默认selector或runtime。Windows离线，不连接实机／用户会话／剪贴板，不推送／发布／部署。原updater、删除、复制与接收预算成果保留。

## 方法与结果

[测试](../../../internal/terminal/v2_saturation_backend_test.go)通过原公开OpenPSMuxV2Input连接固定真实psmux，120×32普通本地shell。测试专用[保留辅助](../../../internal/terminal/v2_saturation_export_test.go)仅等待原dispatcher完成，不消费调用方owner；不伪造wire／typed结果或native完成。依次保留59个ping结果、30个真实input结果，再保留1个完整checkpoint，共60control＋30input。

完全检查可见行后才发原view ACK；从自有shell输出公开合成OSC52，经Go接管后显式拒绝该host意图，无OS剪贴板调用。等待原10s监督发真实探测；同pane第二client仍能绑定／探测。第61个普通控制及第31个普通input拒绝，没有借用保留槽。最后消费原结果，原shell PID／非export变量保持并可输入；关闭及释放所有typed owner后预算0。

- 初次overlay普通通过：10.45s；保存源码后race连续5次，分别10.47／10.48／10.48／10.49／10.49s，总命令54.434s。每次观察到的额度193,208B（不是堆／RSS峰值）。
- 故意移除view／received／consumed／health保留槽的四个overlay负控全部按预期失败：前三类分别报原保留ACK／received／consumed capacity，health在原10s后无探测进展。它们是测试灵敏度对照，不是历史版本缺陷。
- Go terminal vet、source500及Windows terminal测试交叉构建通过，未执行Windows。产品Go／模块／Rust输入逐字匹配3a87a5b，复用它完整普通／race各2,999项、vet／module及4个Go Windows构建证据；那轮完整套件不包含本次两个新增测试文件，不能改称完整3,000项通过。新测试独立运行证据单列。

## 边界

这些输入／控制已完成native工作，仅调用方保留结果；不将其写成90项仍在Main执行。owner数量与193,208B是逻辑容量观测，不包含测试闭包、Go堆／线程／OS。没有测实际Agent回显、UI到物理显示、慢host／慢socket、持续输出、500×200、1000输入×5或30分钟。

该组合补第6.1节的一项真实端点证据；完整公平性、copy-pointer／wheel、自动同步、C行delta、D完整包与Windows 8小时默认shell仍未验收。生产默认关闭，不宣称现场timeout／FREE-LINK已修复。

原始普通／race5次、四负控、source reuse和Windows构建摘要见[归档](2026-12-05-terminal-native-saturation-evidence/README.md)。
