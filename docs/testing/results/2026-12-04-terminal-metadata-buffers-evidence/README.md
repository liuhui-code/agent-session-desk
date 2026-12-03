# 组合／metadata缓冲证据

起点7743011；macOS darwin/amd64、Go1.27.4、Rust1.95.0，固定psmux 3.4.0源。无Windows连接、用户会话／安装、clipboard／编辑器；native只用临时HOME／config／registry的owned shell。纯memory合同无PTY／socket。所有记录仅结构／源码与构建hash、公开合成断言，不含真实终端正文或数据hash。

- `metadata-pool-red`提取旧serde-to-String模式为新边界，满共同池仍能分配；当时模块未注册native，不能称Windows或完整backend复现。`metadata-first-green`为早期9项，最终公共harness另列。
- `metadata-utf8-red`为新增UTF8适配器首次实现的真实缺陷：非法字节后complete错误地接受有效前缀。锁存poison后，`metadata-contracts-green`13项保护所有Unicode切分／半字符／错误隐私／serde字节兼容及可复用buffer编辑；不是原项目或现场曾输出坏UTF8的证据。
- `lifecycle-red`为新计费揭示的原可复用buffer保留：四View关闭，typed等已归还，scratch仍有13,280B；没有证明无界泄漏或OS RSS。对应原试次源／binary指纹在`lifecycle-red-sources`。增加无View／资源拒绝释放后，`native-lifecycle-green`11项含子项通过、0skip。
- `metadata-first-baseline`新增raw-native探针：先证明A得到NC，再让B不attach／resize／输入，B仍得完整JSON及原Session／pane。不是用标dirty的attach掩盖新观察者缺少首帧，也不是v2 ACK／binding验收。
- `public-memory-tests`最终37项／0skip，包含旧cache／reply／typed及本轮编码合同；不要与早期9／13或其他回归相加。
- `cache-uses.json`固定旧126成员源中cached_dump_state的全部引用：除了初始化／clear／push和注释，实际只读is_empty。没有被当历史、发送数据或恢复checkpoint；替换bool的行为由原seen-full／version条件及上述原生probe保护。
- `frozen-final.json`最终binary3.006秒0B／0重复帧、rows-builds39→39；缓存36,728→0B、原shell保留、owned端点最后关闭。不是反馈延迟／RSS／Windows时长验收。
- `slot-cleanup`为实际slot函数提取的poison清理回归，无socket／OS剪贴板／原生panic；具体pass／filtered以原日志为准。
- 最终完整Go race／普通Go的process终态、failed-test列表和两个Windows限定skip见`final-checks.json`；两个skip不代表Windows只剩两项未验，其余原生／build-tag范围也未执行。catalog不运行产品或Windows。
- `source-manifest`130成员与实际两平台源完整集合逐项相同，Cargo.lock不改。`memory-harness-sources`固定真实模块／fixture，`local-source-sha256`固定Go／Rust／工具／patch；source hash不是终端数据hash。
- `native-final-build`／`windows-final-build`／`go-windows-build`与`build-products`记录native及MSVC/Go交叉构建，非Windows执行、认证profile、完整包或更新／回退证明。所有作业确认终态后才归档。

完整A2仍有源格式展开／metadata cache／overlay／其他临时副本及队列／主循环预算未闭合；v1 error／clipboard混槽、完整v2／delta和全部Windows门禁不因本轮关闭。STAB-018纯默认shell闲置根因未复现，不推送／发布或更新用户安装。
