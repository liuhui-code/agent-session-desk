# 原live程序事件：结构证据

[主报告](../2026-12-04-terminal-program-event-source.md)，基线7cbfe0e／设计22951c1。本轮只使用私有Unix后端、公共合成OSC52及受控loopback；没有连接Windows、用户会话／安装／文件／剪贴板。源码／产物摘要不是用户终端数据摘要。

- `program-event-red`与`pre-event-*`：旧服务真实拒绝订阅为control-schema，旧基线源码和二进制身份独立保留。
- `service-build`及`compile-red-event-source.rs`：最初候选缺少闭包Result类型注解的编译失败，不是运行成功。
- `burst-credit-red`／`probe-2`为夹具未指定display-message目标的错误；`probe-3`才到达真实event/capacity被Go泛化的产品RED，`burst-credit-green`保留安全阶段分类后的GREEN。不改现场原因或将夹具失败算产品故障。
- `payload-red`／`padding-red-event-payload.rs`保留不完整padding误收；`final-payload`用真实codec／slots／pool验证合法和非法来源、64 owner／256KiB、早消费但Write未结束、累计／未来回执、末租约回收。无AUTH／native／host模拟成功声明。
- `policy-enable-red`与`policy-red-endpoint-runtime.rs`为初次策略off后原binding不能重试的RED；最终GREEN在`all-event-tests`／`race-event-tests`。不通过重连来绕过此错误。
- `native-event-suite`／`event-rebind-deadline`／`event-source-retirement`及最终事件日志分别覆盖真实64项冻结copy、64KiB分片、政策开关／parser重建、future回执、原writer更换、六次close/rebind和独立约5s事件接管期限。所有文本均为公开合成fixture，host动作替身只拒绝、不调用OS剪贴板。
- `final-wake-weak`、`final-failure`、`final-deadlines`使用真实state／slot／IO／pool，RPC布局明确占位；弱引用对象不提前失去配套租约，首因／EOF／迟到工作保持。2s loopback不代替全部30s边界或Windows。
- `program-event-green-1`为沙箱启动失败，随后`program-event-native-1`在获准私有PTY／loopback执行；`deadlines`沙箱PermissionDenied，最终独立loopback通过。原始日志分别保留。
- `final-*-source-manifest`及`native-builds`／`verified-native-sources`：九角色冻结并实际构建，normal/service等175成员，fault176；测试只注入注册或有限延迟，不替换原AUTH／Main／VT。`build-source-2/3`与`service-2/3`是中间候选，不与最终源码混作一份。
- `all/race.jsonl.gz`与`go-checks`：各2682 pass／2 Windows条件skip；797个Go输入前后一致，vet及模块校验通过。catalog仍是339条设计，不是Windows执行。`windows-products`仅交叉构建正常runtime及Go，无完整包／部署。
- `native-version`保留上游兼容首行tmux 3.4.0与psmux 3.4.0 (unknown commit)，不能凭版本认定产物来源；固定源和二进制另有SHA。`version-check-initial`记录最初只按psmux前缀断言的探针错误，未修改产品版本输出。
- `final-process-audit`只检查本轮私有可执行路径，0匹配、无强制清理。未向用户环境部署，也未推送发布。

最终101份附件共877,652B；`manifest.json`逐项记录大小／SHA，不含自身和本README，gzip均验证解压完整。完整Go事件消费／UI代次、origin yank／Win32副作用、整体credit／输入、全池、delta及Windows完整门禁仍未完成，正常入口未注册。
