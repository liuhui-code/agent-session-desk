# Go事件消费：结构证据

[主报告](../2026-12-04-terminal-event-client.md)，基线6206b30。真实后端均为上一轮私有构建，所有终端内容为公开fixture；没有Windows连接、用户会话／安装／文件／clipboard或自动应答。Go typed API没有host调用。

- `client-api-red`是接口缺失的编译RED，不冒称运行复现；`client-native-first`及`native-client-events`为实际原AUTH／pane的typed交付、明确拒绝消费、64项快慢双client、64KiB和原binding策略重试。
- `client-api-first`保留沙箱原生启动失败，随后获准的私有PTY／loopback执行单独记录，不将它当产品RED。
- `duplicate-receipt-red/green`记录重复不交付却漏回累计回执；`source-alias-red/green`记录delivery配错另一source被误当重复，再以固定窗口撤权。只保存原始RED日志及最终807输入摘要，不声称为每个未提交中间Go源保留了可独立构建的checkout。
- `ordered-consumption`保留后项先完成、caller等待超时、前项完成后累计前缀推进；`event-write-fences`分别暂停received／consumed的实际原Write返回，不能因对端已读取就提前退休。
- `pending-quotas`验证64项与编码256KiB限额，`partial-event-control`验证同decoder的Event分片夹Control。是受控内存连接，不冒称Windows或全部30s／慢sink实测。
- `progress-reserves`为实际准入层60＋4及未开始累计回执合并，started记录不改写；不是未实现的完整60普通输入饱和或慢socket公平性验收。
- `event-first-cause-red`为peer拒绝已观察但返回尚未closed；`first`保留旧未发送回应单元断言op必须未结束的失败；`green`加强为拒绝没有成功证据、同锁closed／首因／op.err、未退休owner仍在。普通本地拒绝不因此关闭binding。
- `typed-events`验证严格schema、三个scope、来源、selector、规范base64、UTF8/NUL及边界、不可变文本／引用预算和header拒绝。`typed-capacity`与probe源码记录Go1.27.4 darwin amd64的实际typed收费，包含保留wire与两份文本；不代表heap/RSS或完整队列／decoder元数据。
- `all/race.jsonl.gz`及`go-checks`为各2723 pass、2 Windows条件skip，807份Go输入前后一致；vet／module／source-limits／catalog分别留证。设计目录仍339，执行状态未提升。
- `windows-products`仅Go交叉构建。`reused-native-products`逐项重验上一轮九角色源码与二进制；本轮没有改或重建Rust，不计新的Windows执行、全包或部署。
- `cache-cleanup`先核对Rust/Windows compiler均为0后只回收私有旧incremental，保留源码／产物／日志且未动活动Go cache。`final-process-audit`只检查复用私有backend可执行路径，0匹配，无强制清理。

39份附件共547,077B，`manifest.json`逐项验证大小／SHA（不含自身和本README），gzip均解压校验。源码／产物SHA不用于用户终端数据。完整UI host／origin yank／输入与credit／全池／delta及Windows门禁继续开放，生产入口未启用、不推送或发布。
