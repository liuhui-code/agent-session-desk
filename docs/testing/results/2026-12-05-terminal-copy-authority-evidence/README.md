# 原始证据：共享copy authority

基线0188bcb。69个gzip原始条目，含index共70个摘要条目，803,799B；逐项压缩／解压SHA256复核通过。SHA256SUMS不包含自身／README。仅公开合成终端内容与结构元数据，不含用户会话／剪贴板或二进制产物。

01新API编译RED；03纯组件GREEN。06／07为固定archive缺少测试文件，08–11保留受cfg(test)保护的模块排除、Unix test-only Stub与参数修正、sandbox loopback失败；所有overlay仅用于隔离test构建，不进入累计产品patch。12实际parser／copy fixture为2 fail／1 pass，18三项GREEN；它没有实际PTY。15冻结旧候选的真实psmux／shell＋Go为ABA接受RED，22 GREEN。23首次全量的legacy拒绝优先级失败保留完整jsonl与前后来源；26–30修正后重建／race，31最终全量与指纹。21不是最终Windows源码，29才是最终未注册runtime交叉构建；32四个Go Windows构建，未执行Windows。

gate-source-audit／四份source manifests区分正常、fixture和最终来源；red／green-test-overlay记录344个缺失测试声明的清单与fixture Stub适配。未包含下一阶段私有草稿。1024／生产base关闭，未宣称pointer、完整A–D或Windows完成。详见[报告](../2026-12-05-terminal-copy-authority.md)。
