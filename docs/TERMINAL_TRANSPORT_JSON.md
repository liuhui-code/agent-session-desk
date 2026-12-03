# v2 JSON 结构预检合同

权威方向沿[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)，信封沿[传输合同](TERMINAL_TRANSPORT.md)。本层是**typed解码之前的结构准入候选**，不是完整消息schema、身份校验、资源验收或已接通的v2端点。旧legacy／compact-v1不调用本层，能力广播和默认runtime不变。

## 调用与失败边界

Go `wirev2.InspectJSON(kind, data)`与Rust `wire_json::inspect`借用不可变payload，成功仅返回整数Usage，不建立DOM、解码字符串、Row或Run对象。调用期间payload不可变；结果不授权输入、ACK、剪贴板、链接或attention。后续仍须匹配schema版本／message type、必填字段和类型、绑定／epoch／序号、几何／文本／链接预算，并在实际typed分配前收费。

`JSONDecoder`／`JsonDecoder`先由现有有界记录decoder取得完整逻辑消息，再预检。任一JSON错误不返回Message／部分Usage，清理view与action组装、封闭该decoder，后续调用不再读取输入；不能为绕过失败在同一运行连接上换decoder。构造新实例只适用于重新验证后的新绑定，测试中的独立字节reader不是产品自动恢复策略。

本层没有timer、socket或worker。实际连接层须继续实现独立control监督、消费credit／公平预算，不能把本API的串行便利wrapper当作UI／控制延迟已经达标。长度、静默／停流和逻辑总限沿ADR，不由JSON语法成功刷新健康证据。

## 固定结构政策

| 项 | 候选合同 |
| --- | --- |
| 编码总长 | 先按kind检查control 8KiB、input/event 96KiB、view 2MiB；空payload拒绝，尾随空白也计总长 |
| 文档 | 一个UTF-8对象，允许JSON四种ASCII空白；不接受BOM、第二文档或半token |
| 容器深度 | 最多16，根对象为1；标量不另加容器深度 |
| 字段名 | 每对象≤64项；非空、≤64B、仅小写ASCII字母／数字／下划线；拒绝转义键和大小写别名，比较借用原字节，重复键拒绝，无哈希授权或动态map |
| 可见集合 | 保留`rows_v2`／`changes`／`runs`名称；必须为对象数组，前两者合计≤200行，单个runs≤500、全消息runs≤100,000；普通数组由总结构预算限制 |
| 重对象字段白名单 | rows_v2行只含`runs`；changes行可含`row`和`runs`；run允许`text,fg,bg,flags,width,link,ul,ulc`。不丢UL／link元数据，也不把本白名单当必填／属性类型已验证 |
| Unicode | 原文必须UTF-8；字符串转义按解码后的UTF-8 byte计费，高低代理项必须成对；不做文本规范化或终端格宽推断 |
| 结构报价 | 上限8MiB；每value 16B、对象32B、数组24B、数组元素8B、字段16B＋键字节、字符串24B＋解码字节，按遍历顺序先取得报价再继续；错误不发布已计的部分Usage |

Usage的DecodedBytes含键和值的解码字节，Strings只计字符串值；BudgetBytes是**保守准入报价**，不是实际typed容量、整个连接内存或RSS。调用者不得先反序列化到任意DOM再使用Usage做事后检查。

所有非重对象的根／控制／输入／事件字段，及重对象字段的必填／值类型／数值范围等，仍待完整typed schema白名单。这一层可接受空对象、巨大指数等语法模型，**不能直接据此进入业务handler**。也不能用字段名／问号猜Agent状态。

## 诊断、来源与兼容

失败仅含固定phase=`json`、原因枚举、逻辑payload字节数与扫描游标。这里的`Read`是JSON游标，**不是socket已收字节**；header/body阶段的实际读取量由信封层分别记录。错误不保留字段名、字符串、URI、payload hash或底层正文cause，默认／debug／JSON格式化均无正文。

政策参考[RFC8259 §4／§8.2／§9](https://www.rfc-editor.org/rfc/rfc8259)：重复名称与不成对代理项有互操作风险，parser可设资源限制。上述canonical键、精确配额及白名单是本项目更严格的v2选择，不把它们归为所有JSON的通用要求；独立实现，无RFC／iTerm2产品代码迁入。

旧Go `PSMux.readScreen`／旧后端格式不切换，v2模块未注册到psmux prepare／连接，不公布任何新feature。完整协商及fallback四组合、原Session/Run／pane、删除屏障、输入单次投递与updater边界保持原合同。

## 未验收与已知边界

本轮合成密集模型（200×160个run片段，2,018,213B）虽未超过2MiB编码线限，仍触发当前8MiB保守结构报价。它不是Windows捕获或完整合法消息schema的证明，**但说明报价会提前拒绝密集表示**。必须在typed DTO／分配租约实现时，用同一模型及真实窗口核对实际容量、旧新buffer峰值和报价，校准前不得推广v2；不能将报价耗尽说成已观测OS内存耗尽。前轮文档误记为2,050,213B；本次按未改动的d33766f fixture复算纠正，原测试日志不变。

后续[完整view schema与容量租约](TERMINAL_TRANSPORT_VIEW.md)已在Go独立实现：私有typed入口保留相同语法／集合边界，按实际目标布局预付新旧owner容量，替代本层通用DOM报价；本API及Rust通用guard保持原政策。相同200×160个run加入身份／必填头后为2,018,629B（增加416B）。原报价拒绝与typed成功分别保留证据，不称为提高限额。产品端点仍未接入。

实际端点、完整schema／身份授权、消费credit、行delta、内存／延迟门槛与Windows实体／8小时验收继续开放。[本地证据](testing/results/2026-12-04-terminal-json-preflight.md)分开记录语法baseline RED、跨语言游标RED、零分配探针、构建和未运行范围。
