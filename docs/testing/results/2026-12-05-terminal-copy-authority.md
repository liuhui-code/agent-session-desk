# ADR-0097：原生共享copy authority

基线0188bcb。保留updater／删除／紧凑帧等提交；Windows离线，不操作用户会话或剪贴板，不推送／发布。1024／生产base保持关闭。

## 行为与边界

原Main的活动AppState增加单调、不可随CopyModeState恢复的authority。固定入口覆盖copy mutators、旧键盘／鼠标／send-keys -X、prompt、重入、resize及真实copy snapshot重建；只读capture／save／idle tick不递增。拒绝peer修改后又恢复相同坐标的ABA；显式变更入口即使无效果也可保守撤权。它不是独立的多client选区或完整pointer权限。

完整view的内部Info保存同一Main捕获结束的stamp，v2 copy在Client原scope／writer检查后核对。已知mode-stale沿原mutation信用／fresh checkpoint路径恢复，不发送PTY字节、不重试旧copy，不影响legacy输出表示。真实gesture未来还须保存自己的stamp，新view不能把旧gesture重新授权。

## RED／GREEN

隔离目录`/private/tmp/asd-v2-copy-authority-20261205`，日志与来源见[证据目录](2026-12-05-terminal-copy-authority-evidence/README.md)。

- 01新authority API不存在为编译RED；02／03纯Rust组件3项通过，含单调／读不变／饱和不回绕。
- 06未选bin时发现固定发行archive缺少13个显式integration test文件；07选bin后仍因缺少test module停止编译。08／16每份完整测试overlay仅排除344个确实不存在且受cfg(test)保护的模块声明；10恢复原util后重复排除其中13个，并为原Windows导向的test-only Stub实现Unix trait空句柄。完整清单与摘要保留，不进入产品patch或正式构建。09保留fixture参数类型修正及Unix Stub编译失败，11保留sandbox loopback拒绝，均不是产品RED。
- 12允许隔离loopback后，真实原生parser／copy helper的3项探针为2 fail／1 pass：peer cursor ABA和旧鼠标变更未撤权，冻结capture／idle不变通过。13添加84处copy影响入口，18同3项GREEN，0.39s。夹具使用原proxy pane，无真实PTY／host clipboard，不算原生终端端到端或Windows执行。
- 15冻结0188bcb候选的真实psmux／shell＋Go探针RED：旧完整view在peer cursor-right／cursor-left后仍被接受。22新候选race下同probe及原键盘／prompt／yank回归通过，4.879s；旧view已知拒绝，checkpoint后新操作及原shell保持。所有剪贴板出口用已证明生效的metadata-only spy，无宿主调用。

## 门禁

- 23首次全量203.909s为1项失败：原mixed-client用例要求legacy退出copy后仍返回`mode-refused`，早于模式准入的stamp检查改成了`mode-stale`。保留原断言，调整检查优先级；不是忽略失败或放宽回归。26／27从固定archive重新准备最终源码／候选；30 ABA、原prompt／yank和mixed-client race均通过。
- 31最终普通／race各3,005 pass、2 Windows条件skip，顶层1,274 pass；分别202.918／209.833s。vet 0.843s、mod verify 1.947s通过。928个Go/module输入及29个native角色前后指纹相同；三个角色使用最终新候选，其余复用原冻结构建，角色数不等于独立构建数。
- 最终106个owned Rust模块，4个新增／变化；累计patch增加原生胶合，Cargo.lock不变。prepare逐文件复核500物理行；产品检查、catalog generated及diff检查通过。
- 28最终原生候选构建36.08s；29最终normal／未注册v2的Windows release交叉构建4m01s，9,866,752B，SHA256 `7e0af01dd437a5cd5c8ef04b65ac19364b572f07ecc6a9b91a588f94f4cd54cb`。21为调整前构建4m11s，不能作为最终源码证据；32四个Go Windows程序交叉构建通过，摘要单列。没有Windows执行或portable全包验收。
- 原生parser fixture的3项18 GREEN使用最终相同的authority／累计patch；最终只再调整copy入口的拒绝优先级，实际socket／PTY由30及31覆盖。测试overlay不进入任一产品构建或新运行时。

## 剩余

stamp只是共享状态权限的一部分；future Main／选区临时对象／可靠yank预留、真实gesture生命周期、Go origin／Connection／UI尚未接通。普通Windows Terminal纯闲置freeze、外层宿主背压与Windows真实输入／复制不在本轮本地探针证明内。完整资源／公平性、画面自动同步、行delta及D实机门禁继续。
