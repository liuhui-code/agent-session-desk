# Main 操作隔离证据

基线 `c49fe58a`，私有工作根 `/private/tmp/asd-v2-main-operations-20261207`。原始文本以 gzip（mtime=0）保存；[index.json](index.json)同时列出解压前／后 SHA256，181 份文件。`run_tests.py`是原测试驱动的逐字留存，使用私有 HOME／registry／空配置、固定测试线程和有限超时；不是产品入口。可将 gzip 解开后检查原日志；不要重写旧日志里的失败。

产物角色：

| 角色 | 固定源／产物 | 用途 |
| --- | --- | --- |
| 原基线 | 前轮 `final7-fixed`／冻结测试二进制 `138-final-rust-full-binary` | 实际 Main 阻塞与完整旧失败对照 |
| 普通生产 source | `green5/psmux-alpha.1`，253 成员 | 不注册 v2，manifest 单独归档 |
| 显式验收 source | `green5-fixed/psmux-alpha.1` | 16383 能力、无故障钩子／spy；真实 release 矩阵／RSS |
| 恢复原测试 | `green5-tests`，1,663 成员 | 与实际编译执行的 `green4-tests` 全成员相同，`82` |
| resize 故障夹具 | `green5-resize-fault`／`85`产物 | 私有 arm 指定原后台 pane，仅一次原 native 调用前延迟900ms，仍调用真实 API |
| clipboard spy | `green5-spy`／`79`产物 | 原剪贴板 helper 改为计数；仅复制交互验证，不作release或RSS证据 |

## 关键日志与失败归属

- `03` 真 capture RED（目标parser占用200ms，Main 208.21ms）；`07` 真错误生命周期RED（锁忙错误结束原请求）；`09/13/26/59`修复及后续回归。
- `16` 真同步 native resize RED（200ms调用占Main206.49ms）；`50`真实双pane边界RED（后台900ms调用使前台Main checkpoint250ms超时）；`51`首个GREEN，`94`最终源码五轮，含前台Main控制回复及精确100字节原生读取。
- `57`句柄真实释放之前发布完成的产品RED；同日志另一个失败是测试对既有reason拼写的错误预期，按已有`native-resize-uncertain`修正。`59`五项resize／七项capture及原有encoding／copy authority／批次通过。
- `53/63/76`完整Rust基线与新代码：92项失败名字集合相同；未删用例或添加白名单。`78`仅Windows测试目标交叉编译。
- `67/77/79/85/86/87`实际构建与冻结摘要；`88`新真实三文件bundle＋显式profile的本地合同；`90`普通profile拒绝。均不构成Windows执行或原生升级验收。
- `68/74`Go普通／race；`69–71/84/91/92`工具、catalog、vet、module。`89`新release真实输入／鼠标／paste／行更新／copy状态／resize／CONTROL／idle矩阵；历史runtime误传目录的启动失败由`93`正确可执行文件补验，不把该失败说成产品回归。
- `66`复制交互测试误用无spy产物，按前提失败；`80`正确spy两轮通过。该平台原helper为non-Windows no-op，不读取／修改系统剪贴板。viewport通过项与copy夹具失败分列。
- `95`20项资源子场景通过但开头与`96`六次OpenTerminal功能检查重叠；独立`97`重测全部20项，`98/99`为结构提取与汇总，以`97`作同条件对照。`96`强制适配器／endpoint路径的Unix夹具不是Windows普通启动。

其余前置失败同样留存：`14`测试类型引用；`19/20`Arc构造的编译错误；`22`重试驱动未处理原Close消息；`33/34/44–49`分窗／身份／Windows字符串命令／裸pane缺Session的夹具问题；`55`在非Cargo目录启动；`52`使用错误构建日志文件名。它们没有建立目标故障条件，不能混作产品性能RED。`36/38`磁盘ENOSPC及随后无法创建重定向文件的工具返回保留；`41`只清理本任务可重建缓存，冻结产物摘要不变，之后使用`CARGO_INCREMENTAL=0`。未清理用户数据或降低产品内存门槛。

`100/101`补测试准备器的已声明symlink拒绝RED/GREEN（最终10项工具测试）；`102/103`证明加输入保护后故障夹具整个manifest逐字相同。`104–106`从固定归档全新准备普通／候选source，两个完整manifest及253成员分别逐字复现。

## 可复跑入口

准备器要求相同发布归档的 SHA256，且 destination 全新：

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/new-source
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/new-source/psmux-alpha.1 --destination /isolated/candidate
python3 -B tools/experiments/psmux-transport-v2/prepare_resize_fault.py \
  --source /isolated/candidate/psmux-alpha.1 --destination /isolated/resize-fixture
```

在最后一棵源中按锁定依赖构建 `psmux`，冻结二进制后：

```sh
ASD_V2_RESIZE_FAIR_BACKEND=/isolated/frozen/psmux \
  go test ./internal/terminal \
  -run '^TestV2SlowBackgroundResizeKeepsSiblingCaptureAndInputResponsive$' -count=5 -v
```

该Go夹具需要本机loopback／Unix PTY，只启动自己的两个原始shell，默认shell显式配置为`/bin/sh`；真实发现pane后使用完整`session:.%id`。无Agent、用户正文、OS剪贴板、用户安装或日常session。

完整Rust输入用`prepare_upstream_tests.py --source ... --base ... --archive ... --destination ... --adapt-for-asd`，归档固定官方`20aa1d7`测试。`cargo test --offline --locked --bin psmux --no-run --message-format=json`后可用留存驱动逐组运行`asd_capture_`、`asd_native_resize_`及空过滤器完整套件，串行、不删原92失败。参考主报告的工具链、source manifest和外部门槛。

Windows整包／真实ConPTY交互／8小时闲置与原生更新回退未执行；复杂格式和其他同步copy／legacy／后台pane仍是本地实现事项，不能把剩余工作全部归因于Windows离线。普通默认未切换，未推送或发布。

`110/111`来自干净代码提交`11c75f3f`的八份Windows交叉构建；各build-info独立压缩留存。`112`只读核对20个私有精确映像，0匹配，不读参数／环境，不作完整OS子树或Windows清理证明。`113`本地材料与253成员源码ZIP摘要，不是portable发布或原生更新合同。
