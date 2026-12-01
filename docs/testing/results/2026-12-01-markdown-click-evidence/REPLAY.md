# Markdown 点击诊断的复查方法

这些是诊断材料，未加入产品测试树或构建依赖。主结论与源码行号见[报告](../2026-12-01-markdown-click-diagnosis.md)。测试通过表示现有接受／拒绝行为符合探针预期，**不表示故障已修复或 Windows 验收通过**。

## 固定来源与完整性

- main：`bc1084719089904f1c473a02eca37977c196afb4`；Alpha 3：`3835d8427d876b80212a1c5ec4fc931888dba36b`。
- 后端：[Alpha 3 的 psmux-source.zip](https://github.com/liuhui-code/agent-session-desk/releases/download/v0.1.0-alpha.3/psmux-source.zip)，SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。以此附件为准，不用 upstream master 代替本包的本地补丁。
- `core-source-comparison.json` 对照 13 个两版相同的产品核心文件；`snapshot-integrity.json` 核对每个隔离 Go 快照的全部原始文件，只增加三份探针。`archive-index.json` 记录本目录所有其他文件的大小和 SHA256，含本说明。没有归档整个源码快照、编译缓存或用户运行数据。
- `rust-library-integrity.json` 核对实际编译的原始 vt100 库文件；`rust-excerpts.json` 记录原样提取的 layout serializer／辅助函数／类型所在成员、行号和摘要。`winlex-provenance.json` 记录纯 Windows 路径函数来源与适配。MIT／Go BSD 完整许可随存；无产品代码复用。

## Go 应用路径

在新的临时目录，分别从上述两个提交 `git archive COMMIT internal go.mod go.sum` 安全解包（拒绝越界路径及符号链接）。不要覆盖用户工作区。依次复制：

| 存档材料 | 临时快照内的目标 |
| --- | --- |
| ui-probe_test.go.txt | internal/ui/md_diagnostic_test.go |
| box-probe_test.go.txt | internal/ui/md_box_diagnostic_test.go |
| mouse-capability-probe_test.go.txt | internal/ui/md_mouse_capability_diagnostic_test.go |

使用 Go 1.27.4 与各快照原始 go.mod／go.sum，在该快照内执行（将 `EVIDENCE` 换成此证据目录的绝对路径）：

```sh
ASD_MD_DIAGNOSTIC_FRAMES="$EVIDENCE/frames" go test -count=1 -json ./internal/document ./internal/ui ./internal/manager -run 'Test(Markdown|DiagnosticMarkdown)'
```

两版最终结果分别为 `main-components.jsonl` 和 `alpha3-components.jsonl`；summary 从对应 JSONL 的 test pass／fail／skip 事件统计，不把 package pass 再加一次。每版 12 顶层／47 含子项：UI 9／33、document 2／13、manager 1／1，零失败／跳过。没有运行 Windows build-tag 的 opener 测试。

边界：生成帧由 net.Pipe 合成控制端交给真正的 OpenPSMux 解码；SGR 鼠标由固定 Ultraviolet EventDecoder 解码，再经真实 Model 路由。documentFixture 的 resolver 和编辑器是替身；可选 ProgramMouseConnection 也为写入计数替身。真实本地文件解析只用 Go 测试的 t.TempDir 文件，原 Run／目录服务为受控替身。这不是一个真实 Agent、psmux daemon 或 Windows 端到端环境。

## 固定后端解析与快照

在独立临时目录建立相邻的 `rust-vt100/` 与 `rust-probe/`。从已验 SHA 的后端源归档恢复完整 `crates/vt100-psmux` 到前者；把 `fixed-serializer-main.rs.txt` 放到后者的 `src/main.rs`，另两个 Cargo 材料去掉 `.txt` 后放在后者根目录。检查原库文件和提取片段的摘要；不按 probe 重新实现 parser。

在 rust-probe 中，先建立一个新的空 frames 输出目录，再运行：

```sh
cargo run --offline --locked --quiet --manifest-path Cargo.toml -- /absolute/path/to/new-frames > result.txt 2> build.txt
```

输出目录由第一个命令行参数传入，必须提前建立；使用新的绝对路径，不要覆盖已有证据。Cargo manifest 依赖相邻原始库，具体依赖解析由随存 lock 固定。本轮使用本地已缓存依赖，无网络下载；若另一机器缺缓存，先按 lock 准备依赖。

`rust-result.txt`／`rust-build.txt` 是成功执行原始输出；7 组原始输入直接写在 main.rs，逐组断言实时与 snapshot 序列化的 JSON 相同。frames 下是最终帧：普通路径、Markdown、三种 OSC 8 标题、ZWJ 前缀、满宽上一行加硬换行。未执行 ConPTY／服务器／native client；纯 parser 的保留能力不能证明现场字节到达。

## Windows 路径词法

在新的临时目录建立只含 `module asd-md-winlex-diagnostic`、`go 1.27.4` 的 go.mod。将 winlex.go.txt／winlex_test.go.txt 去掉 `.txt`，执行 `go test -count=1 -v`。测试保存 19 个词法观察与关键断言，原始输出为 winlex-result.txt。

这里原样提取产品 referencePath／NeedsDirectory 和 Go 1.27.4 的纯 Windows filepath 函数；GOOS namespace／路径函数入口由适配器指定 Windows，stringslite.IndexByte 使用等价标准函数。**不是设置 GOOS=windows 后执行二进制，也不是 Windows 文件系统测试**。没有执行 EvalSymlinks、Stat、ShellExecuteExW、COM 或 Notepad。

复查以存档探针、固定来源、摘要与上述独立目录步骤为准。全程没有真实编辑器调用、远程连接或用户文档访问。
