# 列表前端完整回复：原始证据

这是隔离的native Unix／协议peer／合同与交叉构建记录，不是Windows实机执行。所有terminal内容来自公开自造夹具，不连接用户会话／Agent，不操作剪贴板。

每个`.gz`保留完整原文件，`index.json`记录原始／压缩大小与SHA256；中间失败也保留。当前驱动根为`/private/tmp/asd-v2-listing-response-20261208`。索引不含二进制或用户运行数据。

- 01真实原生server＋CLI RED：700ms合法格式被旧500ms读错误变成空成功。
- 02–11中间准备／编译，04最初编译错误、09双FIN后timeout设置失败；13新6项真实socket合同GREEN。
- 12三轮debug原生GREEN；14–16受控CLI夹具的连接探活／quoted argument修正；20七场景最终GREEN。
- 17–19最终固定源／无fault runtime候选／原上游测试恢复；21–23完整优化native、Windows及完整Main单元编译。
- 24完整恢复Rust套件原始日志及退出状态；29同前轮逐项失败对照，不以非零隐藏既有失败。
- 25最小双FIN／SO_RCVTIMEO实验；26基础Go/race/vet/module/source/catalog/preparer检查。
- 27完整Windows Main单元目标no-run；28 source差异、30配套产物大小与摘要。
- 31固定优化runtime：三轮真实格式／CONTROL／paste／新列表与故障矩阵。
- 32–34沿原20场景的1／5会话、500×200、慢TCP消费者及RSS预算基线，均非TUI实体反馈。
- 35–38完整source manifest与上一轮source，区分288成员candidate与1698成员恢复test树；不是将上游测试覆盖到release源。
- 40／41干净提交Go程序及配对材料；42历史／当前Go client互通、43新列表CLI＋旧Alpha5 server、44完整验收profile＋owned OpenTerminal。
- 45最终基础检查；46八场景三轮，含两个慢server的整次4s期限；47／48旧bundle按预期拒绝，49最终启用的listing native race。
- 50精确private镜像审计，记录comm路径匹配数，不读取其他进程参数／环境，不发送信号。

## 复跑

使用仓库固定Go／Rust工具链和已下载的固定源归档，先校验摘要，再在全新隔离目录准备：

```sh
python3 tools/experiments/psmux-transport-v2/prepare.py --archive /ABS/fixed-source.zip --destination /ABS/fresh-source
python3 tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py --source /ABS/fresh-source/psmux-alpha.1 --destination /ABS/fresh-candidate
python3 tools/experiments/psmux-transport-v2/prepare_upstream_tests.py --source /ABS/fresh-source/psmux-alpha.1 --base /ABS/fixed-source.zip --archive /ABS/upstream-20aa.tar.gz --destination /ABS/fresh-tests --adapt-for-asd
```

`prepare.py`对归档／patch／模块hash校验，candidate仅注册AUTH后的正式入口及能力，恢复器不覆盖production／Cargo.lock。35–38可逐文件复核；固定源ZIP `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，上游MIT `20aa1d7254ee93f64dafa059ef89341d9767470a`，上游归档 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。本轮Cargo.lock与前轮完全相同；相对原发布归档的既有libc根依赖边不伪称未变化。

对candidate执行`cargo build --offline --locked --release --bin psmux`，Windows用现有`cargo xwin build ... --target x86_64-pc-windows-msvc`；对恢复树运行完整`cargo test --offline --locked --bin psmux`，在独立HOME／PSMUX_DATA_DIR／TMPDIR、空配置、禁warm条件下，单线程执行。`run_tests.py`先冻结binary，拒绝零测试，有限期限；完整套件非零时与29逐项比对，不能跳过96项失败。

Go本地原生测试只设置明确的当前opt-in，先移除环境中旧`ASD_*`再运行。`ASD_LISTING_BACKEND=/ABS/psmux go test ./internal/terminal -run '^(TestNativeListingCLIWaitsForCompleteDelayedFormat|TestListingCLIRefusesIncompleteOrUnboundedReplies)$' -count=3`。前者是原生server，后者是受控TCP peer；设置`ASD_LISTING_SERVER_BACKEND=/ABS/old-psmux`可实际对照新CLI＋旧server。两个夹具均只使用自己的registry；forced Unix的Windows式文件名镜像不算Windows路径验收。

`ASD_LEGACY_FORMAT_BACKEND`／`ASD_CONTROL_SHELL_BACKEND`／`ASD_CHECKED_FORMAT_BACKEND`／`ASD_LEGACY_PASTE_BACKEND`分别启用31中的真实测试。资源32用`ASD_V2_LINE_BACKEND`配合`ASD_V2_RESOURCE_ROUNDS=5 ASD_V2_STARTUP_ROUNDS=5 ASD_V2_SLOW_SOCKET_ROUNDS=5`，选`TestNativeLineResourceAndFairnessProbe|TestNativeWholeViewStartupResourceProbe|TestNativeKernelBackpressureKeepsSiblingClientResponsive`；等全部构建及其他测量结束后运行，禁止并发负载污染基线。

`half_close_probe.py`只用公开7字节loopback数据。`run_repo_checks.py`清除opt-in；所有native opt-in在基础套件跳过，实际执行另列。`freeze_artifacts.py`只更新显式验收pin，`build_go.py`要求干净本地提交并核对revision与vcs.modified=false，`package_materials.py`核对完整源和bundle；均不发布／安装。驱动中绝对路径需对应自己的隔离根，不能改成用户目录。
