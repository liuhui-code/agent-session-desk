# ADR-0097：组合缓冲、metadata编码与无用画面副本

起点本地 `7743011`；继续[完整矩阵](2026-12-03-terminal-transport-implementation.md)，不推送／发布，不连接Windows或操作用户安装／会话。这是A2后续，不是完整传输／Windows验收。

## 源码确认与实现

原 `server/mod.rs` 的 `cached_dump_state` 两个生成分支都复制完整画面，却只用`!is_empty()`判断是否有过完整来源。没有读取其内容，也不用于发送、重连或复制历史；原引用清单和文件摘要另存。替换为布尔来源标记，保留data version、dirty及每client seen-full条件；它不是v2 ACKed checkpoint／消费回执。

组合buffer改为已有共同32MiB池的 `CaptureText`，完整logical编码仍按既有8MiB减4KiB producer上限，原ASD 2MiB wire限制不变。仍在活动视图期间复用capacity，避免每次重建都申请整屏；无视图时在原主循环下一tick归还，资源拒绝也立即丢弃scratch。状态标记／version只在完整buffer成功时更新，部分JSON不发布。这里的“释放”是对象／租约归还，不等同OS立即归还RSS。

`frame_text`让原append helpers同时支持String与有界buffer；转义通过借用式Display直接写入，保留旧反斜线／控制字符拼写及Unicode，不再为每个转义字段先复制String。`frame_json`用serde流式写到leased buffer，client-render-options不再先生成无预算的完整JSON String。UTF8固定4B桥接支持任意合法分割，不因中途字符边界拒绝；坏／半字符不能把有效前缀当完成结果。resource错误锁存并拒绝整帧；其他可选render-options编码失败沿原默认降级，不输出错误中的原值。

没有新增轮询、worker、输入旁路、能力广播或默认runtime切换。原VT／history、pane与Session/Run边界、复制／鼠标／键位合同不改；旧协议error／clipboard混在可替换slot的已知缺口仍未升级为可靠事件。

## TDD与本地证据

macOS darwin/amd64、Go1.27.4、Rust1.95.0；固定source／Cargo.lock不变。纯内存harness无PTY／socket；native场景只有临时HOME／config／registry的owned shell，无OS clipboard／编辑器／用户终端内容。

- 提取原serde-to-String路径的metadata边界，在共同池满时仍成功，合同RED；这时新模块尚未注册native入口，不能称完整backend或Windows现场复现。有界encoder接入后GREEN。
- 新增UTF8桥接第一版把`a + 非法字节`的有效前缀视为complete，独立RED；加poison状态后拒绝所有后续完成。测试含Unicode所有分割点、半字符、serde字节兼容、源值不进错误文本、可复用buffer的pop／clear／release。
- 组合buffer刚计费时，原有关闭四视图测试RED：typed／row等已释放，scratch仍保留13,280B。补无视图释放后原native合同通过；这是实际backend容量生命周期证据，不能从它推断Windows冻结或无界泄漏。原Raw String曾保留的OS工作集未测。
- 早期native定向race11项含子项通过、0skip；原shell PID／未导出变量／新输入、复制／选区／搜索、Unicode／OSC8／500×200及真实2MiB超限拒绝保持。后补首帧case另有原始日志，完整最终轮单列。
- 新增首帧原生probe：旧raw观察者先得到NC，新观察者不attach、不resize、不发送shell命令，仍收到完整JSON且Session／pane身份正确。避免用会主动标dirty的attach来掩盖NC首帧缺口；不是宣告已实现v2绑定。
- 最终公共harness37项通过、0skip，包含旧cache／reply／typed合同，不与其他轮次相加。所有错误日志仅保存结构与公开合成断言，不保存真实终端正文、URI、clipboard、输入或内容hash。

最终完整普通Go与完整race各2311项含子项通过、各2个Windows限定skip；并非只有这两项Windows工作未完成。vet、go mod verify、生产源行数和339设计catalog通过；catalog不运行产品测试。prepare130源成员完整集合／摘要与实际两平台构建源一致，Cargo.lock未改。全部本轮作业已确认终态，失败轮独立保留。

最终native psmux SHA256 `23ce8991b1f777374b2b0d5ff50c926ffd33065b1d37e8995623bee606446ff8`。Windows MSVC release交叉构建4m31s exit0：9,598,464B、SHA256 `0c60ebdcc450aae814c5f55fa489c0c0180249ceb99a0d7468e3193a6c531c75`；Go Windows产物27,095,040B，摘要另列。未执行Windows或认证新bundle/profile。冻结copy最终3.006s、0B／0重复帧、rows-builds39→39、cache归零及原shell保留；不是Windows反馈／RSS／8小时通过。

完整原始记录、源manifest和构建摘要见[evidence](2026-12-04-terminal-metadata-buffers-evidence/README.md)。最终检查的process终态与failed-test列表独立判断，不能只看最后一个包的pass。

## 完整目标仍保持

A2仍有源头格式展开／windows、tree、bindings等metadata cache与typed／overlay临时对象、旧CONTROL转发、directive／wake／channel节点及主循环工作预算待闭合。不能将已接入对象的32MiB租约说成全部传输／进程工作集硬帽，也未完成资源／延迟门槛。

完整v2协商／schema／binding／单次输入／可靠事件／credit／独立健康，ACK行delta及Windows完整包／8h／资源门禁继续。当前只广播compact-v1，独立codec未接端点；没有修改updater／删除撤销保护或用户运行中的安装。STAB-018纯默认shell闲置根因未复现；Windows Terminal最右侧宿主滚动条、实体交互及Agent返回仍待验，不把这轮buffer优化写成现场修复。
