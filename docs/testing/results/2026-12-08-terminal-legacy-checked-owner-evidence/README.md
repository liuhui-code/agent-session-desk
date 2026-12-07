# raw checked owner：原始证据

仅隔离native Unix／合成所有权／交叉构建，没有Windows连接、用户会话或真实Agent交互。所有内容来自公开自造夹具，不读用户终端正文／输入／剪贴板。`.gz`完整保留原日志，`index.json`核对原始及压缩大小／SHA256，不能以零测试／编译／skip代替原生执行。

当前驱动根`/private/tmp/asd-v2-legacy-checked-owner-20261208`。生产修复源与中间编译树分开，所有中间失败保持：

- 00自动审核超时未执行，拆分准备／原生探针后一次重试成功；无安全性拒绝结论。
- 01普通CLI fixture未进入目标，不能算RED；02真实AUTH raw双pane 713397µs RED。
- 03–11中间源／编译／固定租约合同；12 capture GREEN，但生命周期fixture初始CLI赋值基线错误；13明确target仍未建立raw基线；14改为直接raw赋值和直接raw观察且先断言原值，完整生命周期通过。
- 15–25中间final树及完整Rust；19共享xwin cache symlink竞争，21完成后22串行构建成功。并非产品Rust错误，不删失败日志。
- 26普通Go／race／vet／module／source500／目录／preparer检查。
- 27–33 closed树预付描述符搬移重叠，含中间完整Rust；54–56 sealed树再封住额度失败后的全部原owner投递，后者才是最终源。
- 35–38最终sealed源／candidate／恢复test完整manifest及前轮baseline。34／39最终源码／Rust逐项对照。
- 57／58完整sealed native／Windows optimized；59／60完整Main单元目标编译与实际单元运行。Windows编译不算执行。
- 61最终native三轮90通过；62历史／当前client互通，63验收profile实际OpenTerminal，64新CLI＋旧server，65最终native race。
- 46–48安静资源／slow TCP／RSS；49旧／新冻结binary配对计时，六份均exit101，collection完成不是门槛通过，collection-status明确false。
- 50最终sealed Windows单元no-run；51旧bundle预期拒绝，52精确镜像审计，66最终静态合同；40／41为干净提交配对材料。

## 复跑

使用固定Go1.27.4／Rust1.95.0及已有离线依赖，按[前轮准备命令](../2026-12-08-terminal-listing-response-evidence/README.md)在新目录准备，prepare现在同时校验并应用legacy-checked-owner.patch及format_values模块。固定原始ZIP、上游commit／归档及MIT许可证保持；MODULES逐文件≤500，candidate只注册真实AUTH入口和feature，恢复器不覆盖生产源或Cargo.lock。

对candidate运行`cargo build --offline --locked --release --bin psmux`；Windows用现有xwin/MSVC目标，避免多个xwin进程同时初始化同一cache。对恢复test树运行`cargo test --offline --locked --bin psmux --no-run --message-format=json`，使用`run_tests.py`冻结实际binary，在独立HOME、TMPDIR、registry、空配置、禁warm条件下单线程运行`format_values::tests`、`legacy_format::tests`、`control_command::tests`与完整套件。完整非零仍需39逐项比对；不得跳过原有失败或放宽500ms同步输出计时门槛。计时样例在原、新冻结binary上安静配对运行，不能将失败数减少直接记为产品收益。

先清除旧`ASD_*` opt-in，再明确设置`ASD_LEGACY_CHECKED_BACKEND=/ABS/owned/psmux`，运行：

```sh
go test -json ./internal/terminal -run '^(TestLegacyCheckedSlowExpansionKeepsSiblingResponsiveAndCommitsOnce|TestLegacyCheckedFailurePreservesValueAndLongBodyOutlivesExpansion)$' -count=3
```

前者真实AUTH raw，两个pane，700ms有限helper、前台capture／input、独立CONTROL、helper次数及原scope／shell；后者直接raw建立／读回原值，超过2s展开的副作用被拒绝，2300ms正文完成一次，条件0／1分支与原shell保持。既有CONTROL、只读legacy、64KiB paste、新列表及受控列表故障矩阵分别以原opt-in执行；测试都只操作自己的registry／临时文件，绝不改成用户会话。

配套Win构建／runtime pin只针对显式验收profile，普通无标签未提升。build_go要求干净提交并核对8程序revision／vcs.modified=false，package_materials核对290源成员／三runtime文件及全部SHA。所有这些仍是本地材料，Windows portable实际启动、升级回退、实体键鼠／IME／clipboard及8小时普通shell闲置恢复单列待验。
