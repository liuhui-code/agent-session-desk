# ADR-0097 §6.10 本地证据

对应[报告](../2026-12-08-terminal-format-operators.md)。原始输入均为隔离的公开fixture、固定源码及替身，没有读取用户会话、表单、安装或Windows环境。归档保留原失败；index.json同时列出原始字节数／SHA256和gzip字节数／SHA256。gzip使用mtime=0，没有二进制、用户终端正文或凭据归档。

## 角色

| 编号 | 内容／判定 |
| --- | --- |
| 01 | 初次误指manifest目录，未开始构建；不是产品失败 |
| 02／03 | 实际格式隐藏512KiB捕获替换RED |
| 04–06 | replacement首次GREEN、最小负数trim取负panic RED；04／05曾等同一artifact锁，作为中间角色 |
| 07／08 | 正式green2加测试overlay，仅作trim GREEN／500ms parser锁RED |
| 09／11 | parser修复；11一个错误模块名运行0项，驱动125，不计通过 |
| 10 | 首批Go／race／vet／module／源码／目录／准备器检查；最终以23为准 |
| 12 | 正式final恢复原上游测试构建，未用手工overlay树 |
| 13／14 | 正式final-fixed无故障native release／Windows release交叉构建 |
| 15 | 未提权Go包测试遇sandbox loopback bind拒绝，原始失败保留，后续23实际成功 |
| 16／17／18 | 16多一个错误过滤器0项，保留125；17实际注册清单；18修正后50项执行通过 |
| 19／26 | 完整原Rust及ASD回归，4838／96／1；相对前轮失败集合无增减 |
| 20 | 正式native／PE／DLL与268成员source manifest摘要 |
| 21 | 实际三文件candidate bundle／updater／CLI race合同，受控安装模型而非Windows执行 |
| 22 | 三轮实际AUTH／CONTROL、同shell和scope、拒绝／正常值／后继输入 |
| 23／25 | 最终Go检查及ordinary profile拒绝candidate边界 |
| 24 | Windows完整Rust Main测试目标cross-build，不是执行 |
| 27–29 | 全部编译／功能检查结束后的同条件20资源子场景及原RSS门槛检查 |
| 30 | 显式profile candidate／OpenTerminal各三轮实际Unix PTY，非ordinary默认或Windows |
| 31／32 | 逐成员摘要／实际执行计数及8个精确自有映像只读匹配；0匹配不等于完整子树或Windows清理证明 |
| 33／34 | 干净5a7bd5b3代码的八程序Windows交叉构建及14项本地材料摘要；非发布包或原生执行 |
| 35 | 实际两个regex crate各自VCS及接口源码哈希，不更换依赖 |

中间准备目录和test binary只保存在私有临时根，不能将04／07 overlay的manifest当最终构建输入。final与final-fixed逐成员manifest另存归档，fixed只改变经过AUTH的端点注册／能力位；没有fault hook／clipboard spy。原始上游恢复／测试适配器保持，不删除或缩小四项超额paste测试。

## 复跑

使用仓库声明工具链、原固定ZIP和上游20aa归档：

```sh
python3 tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/prepared
python3 tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/prepared/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/tests --adapt-for-asd
python3 tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/prepared/psmux-alpha.1 --destination /isolated/candidate
```

Rust测试用`CARGO_INCREMENTAL=0 cargo test --offline --locked --bin psmux --no-run --message-format=json`生成可复查目标。run_tests.py读取该JSONL并冻结binary，在独立HOME／XDG／registry、单线程中运行；它明确拒绝0项。定向过滤器为`asd_control_`、`format_replace::tests`、`format_trim::tests`、`format_lock::tests`、`control_command::`、`native_payload::`、`native_paste_budget::`；空过滤器执行完整套件。compare_rust.py按完整名称和终值计数与前一实际日志对照，不能只比较总数。

实际CONTROL：

```sh
ASD_CONTROL_FORMAT_BACKEND=/isolated/frozen/psmux \
  go test -json ./internal/terminal \
  -run '^TestControlFormatRefusalPreservesOriginalPaneAndCommandConnection$' -count=3
ASD_V2_FIXED_RUNTIME_DIRECTORY=/isolated/fixed-windows-bundle \
  go test -race -tags transportv2runtime -json ./internal/backend ./internal/updater ./internal/cli
```

Windows构建使用原离线xwin cache和固定Cargo.lock；PE／DLL仅做哈希与隔离安装模型检验。普通构建仍拒绝候选，未声称整包原生升级／回退、物理按键、宿主反馈或8小时闲置验收。请继续执行ADR-0097完整门槛，不能把本目录作为default promotion签收。
