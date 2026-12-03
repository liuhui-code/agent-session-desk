# v2 JSON预检：深度、结构报价与重对象白名单

2026-12-04，起点 `2fd4cfc`。推进[ADR-0097完整矩阵](2026-12-03-terminal-transport-implementation.md)的B前置层；不是v2端点或完整目标完成。保留已有兼容writer／updater／删除提交，不操作用户会话、不连接Windows、不推送发布。

## 实现与RED

Go [JSON guard](../../../internal/terminal/wirev2/json_guard.go)／[lexeme](../../../internal/terminal/wirev2/json_lexeme.go)与Rust [wire_json](../../../tools/experiments/psmux-transport-v2/wire_json.rs)／[text](../../../tools/experiments/psmux-transport-v2/wire_json_text.rs)独立实现借用式扫描；政策、报价算术与权限边界集中于[JSON合同](../../TERMINAL_TRANSPORT_JSON.md)。没有复制第三方parser或升级依赖。

TDD先用临时`json.Valid`语法baseline实现新API，17层语法合法对象被错误放行，RED exit1；它不是已发布版本存在同名API的证据。递归扫描限定容器深度／固定字段span，随后矩阵验证字段重复／canonical别名、集合与保守报价。Go/Rust真实stdio对照另发现坏hex转义错误游标差1B（Go11／Rust10），RED；统一为已消费的游标后同组对照通过，未通过隐藏该字段使测试变绿。

JSON失败不发布Message／部分Usage，封闭decoder，两个未完成组装槽释放；之后不再读下一记录。Rust在真实record decoder两槽各持有半条消息时，以test-only System allocator统计证实失败后无额外保留，且不再消费reader。Go公共wrapper同样校验封闭／不返回部分内容，实际清空调用沿原decoder.fail。

## 验证范围与限制

同一组44项合成模型经Go和真实Rust inspector对照完整Usage／拒绝原因／游标，另用24B物理信封验证Unicode跨片与小control先完成、坏control不继续。原始UTF8与转义代理对用独立手算golden确认decoded=10B／报价114B，不能只靠两份port相互证明。各kind的精确编码上限及＋1空白也分别验证。

Go成功扫描热身后0 heap allocation；Rust成功及480KB小对象膨胀拒绝均由test-only allocator观测0次分配，没有建立DOM／解码字符串。它不是实际typed解码、RSS或Windows输入延迟数据。2秒fuzz初轮120,427次无失败，后续完整检查分列，不能作为长时稳定性结果。

拒绝均只保留phase／固定reason／长度／扫描游标；stdout peer没有回显payload。没有读写host剪贴板、打开URI／编辑器、注入输入、推断form或创建attention。缺少完整schema／绑定时，空对象及属性类型不合法的模型仍可能过本层，不能直接进业务handler。

密集集合2,018,213B未超wire却触及报价已作为44项之一公开保留；下一步须结合typed分配容量校准，不以该保守拒绝宣称8MiB实际内存验收。v1 readScreen、psmux候选模块和默认profile未注册本代码；app依赖图与构建另存，不把测试peer当新runtime。字节数于后续typed轮按d33766f未变fixture复算，纠正文档原误记2,050,213B；原始测试日志／source manifest不修改。

## 完整检查与构建

原始结果和源／产物摘要见[证据目录](2026-12-04-terminal-json-preflight-evidence/README.md)。Go ordinary与race完整运行均exit0，各2446含子项pass、2项明确Windows条件skip；新JSON定向race97项通过、Rust含原信封合同11项通过、无隐藏skip。vet／mod verify、源码上限、catalog／文档链接检查通过；catalog仍339设计用例、产品执行0。

最终Rust stdio peer源冻结，15个相关仓库源hash核对一致。native peer 544,736B、SHA256 `34fc35acf84ab009bfeeb4237a0b202b35859fbafe36441bd71f3717d3d6e12a`。同源Windows MSVC probe交叉构建0.96s exit0，150,528B、SHA256 `d460012086591eefbe6177297eef7a20cf0abf2fb30f6d76936246a2f7298c41`；Go Windows wire测试程序与App分别7,057,408B／27,095,040B，摘要另列。没有运行Windows程序或生成新psmux bundle／profile，probe不是terminal backend。

GoApp依赖图不含wirev2；psmux prepare也未复制／注册JSON模块。此次完整native后端回归仍使用原`2fd4cfc`候选，不能把它计成新JSON路径的ConPTY验证。没有对本层再跑Windows真实Agent、宿主输入／滚动或长时门禁。

## 剩余目标

完整消息schema／白名单／必填与数值检查、实际分配租约、capability与binding、native单次输入回执、事件／credit、独立健康、ACK行delta均继续。A2源格式／metadata cache／overlay／其他队列和调度也未闭合。Windows普通shell纯闲置STAB-018、Agent返回、实体输入／宿主滚动条、8小时、完整包／更新回退未验证，不能据本轮关闭。
