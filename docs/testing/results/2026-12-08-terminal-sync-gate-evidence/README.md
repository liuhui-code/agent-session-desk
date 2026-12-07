# 同步输出：原始证据与复跑

固定生产函数片段、实际native Unix PTY、完整Rust与交叉构建分开；无Windows连接／执行、用户会话、真实Agent、剪贴板或编辑器操作。所有字节来自公开自造夹具。`.gz`保留原日志，index记录原始／压缩大小及SHA256；binary不入仓库。

驱动根`/private/tmp/asd-v2-sync-gate-20261208`：

- 01 manifest校验后的生产函数片段，4.18MB／255批／空返回累计容量约1.06GB RED；不是峰值RSS。
- 02固定源准备，03同样实际片段三个合同GREEN，容量0；不替代真实backend。
- 04初版native夹具未到预定文件，05测试诊断format类型错误；08以ASCII命令生成同样UTF8输出，旧runtime基线原子性／idle flush／原shell通过。未据初版失败指认产品Unicode输入问题。
- 06无fault候选，07恢复固定原始tests；09／10完整优化native／Windows，11／12完整Main单元编译、3新／16旧合同及全套。
- 26普通Go／race／vet／module／source500／目录／preparer；30配对artifact，34／39精确源／失败对照，35–38完整source manifests。
- 46–48安静20场景资源与slow TCP／RSS；49交替旧／新冻结debug binary各3轮，原500ms门槛旧失败、新通过，没有换优化等级。
- 50完整Windows单元no-run，51旧bundle预期拒绝，52精确private镜像审计；61最终native三轮93通过；62旧／新client互通，63实际验收profile／OpenTerminal，65 native race，66最终静态合同。
- 40／41为干净提交上8个Windows程序与291源成员／runtime／MIT配对材料，不能称为原生portable升级验收。

## 复跑

沿[前轮固定源准备](../2026-12-08-terminal-legacy-checked-owner-evidence/README.md)用相同固定ZIP／MIT上游归档／离线工具链，在新目录执行prepare、prepare_candidate_runtime与prepare_upstream_tests。prepare新增sync-hold.patch和owned tests；仅src/pane.rs改生产行为，source目录受manifest校验，MODULES每文件≤500。candidate不含fault／clipboard spy。

`probe.py SOURCE LABEL`校验该source的manifest与pane hash，截取实际SYNC常量／marker scanner／SyncGate字节，写入临时Rust test程序并记录原片段与owned test的SHA；使用仓库固定Rust编译执行3项合同。这是生产代码片段，不是替身，也不是完整应用。01／03标签须用全新目录，不能覆盖旧证据；旧函数对应前轮sealed源，新函数对应本轮final源。

完整恢复树`cargo test --offline --locked --bin psmux --no-run --message-format=json`后，run_tests冻结binary，独立HOME／TMP／registry、空配置、禁warm，单线程执行pane::asd_sync_hold_tests、pane::test_sync_output_gate和完整套件。12完整非零时仍需39逐项分析，不得跳过其余95失败。pair_sync_gate在相同环境直接执行原测试--exact --nocapture，不改500ms或优化等级，输出逐样本和binary SHA。

清除旧ASD_*后，`ASD_SYNC_GATE_BACKEND=/ABS/owned/psmux go test -json ./internal/terminal -run '^TestNativeSynchronizedOutputPreservesAtomicFrameIdleFlushAndShell$' -count=3`实际启动private PTY／view。fixture保持ASCII输入产生UTF8输出，断言written receipt、完整帧与无撕裂、约1s无输出flush、原scope和原shell后继输入；不代表IME／Windows Terminal或8小时。61其余既有opt-in沿前轮说明，资源46全部构建退出后运行相同20场景，避免污染基线。

build_go要求干净提交并核对8程序revision／vcs.modified=false；package_materials逐字节核对291成员ZIP与全部SHA；不安装／更新／发布。普通default v2仍关闭。Windows实际启动／升级／回退、真实Agent与Host键鼠／IME／clipboard／右侧滚动条及8小时idle另列待验。
