# 2026-12-15：终端预置配置与新 Tab

按用户选择和 [ADR-0114](../../adr/0114-terminal-profiles.md)，关联 FL-001／FL-003／FL-018、FR-01／FR-03／FR-11。基线 main `f7526efc`，实现与本报告同提交，可用 ADR 文件 Git log 定位。环境为 macOS、Go 1.27.4 darwin/amd64；Windows 构建仅为交叉编译。

## 实现

管理模式 `P` 打开名称搜索列表，方向键／鼠标选择，Enter／Open 新建当前工作台 Tab 并执行一次首条命令。Ctrl+N 新增、Ctrl+E 编辑、Ctrl+S 保存；Delete 的确认默认为取消，y 只删除预置记录。名称、目录、命令独立保存在 metadata 同级 `terminal-profiles.toml`，64 项／1 MiB，严格 schema 1 校验。已有作者模板保持只读，未增加依赖、数据库迁移或 runtime 更新。

命令使用已有普通 shell 启动参数合同，环境来自默认模板，目录按显式预置／组／模板／系统默认优先；保存不启动，重复提交只创建一次，新 Tab 聚焦而原 Run 身份／输入不变。保存和启动前重新读取，发现已观察库被改或所选项被改时拒绝；不宣称跨进程 CAS。创建不确定时本 UI 实例不再通过预置启动重试；重连不重放。渲染／鼠标共享几何，复用现有 tokens，启动需至少 28×12 且选中行可见。

## RED 与修复

- 配置库骨架先失败（library-red），实现后通过；管理 P 未接入时模型失败（ui-red），再接通导航、加载与渲染。
- 第一次流程测试误把已经 Resolve 的 `/bin/sh` 与未解析的 `sh` 作字符串比较，修正夹具先按 basename 校验既有首命令结构；没有放宽实际 startup／cwd／env／新 Tab／输入断言。
- 排空测试第一次把 F6 合法引发的 `size:73,30` 当作输入污染，修正观察仅过滤 resize，仍精确要求唯一原 Run 文本为 `paste:accepted draft`，没有修改产品输入路径。
- 复核发现删除确认期间粘贴搜索或滚轮可以移动所选项。独立 RED 实际删错配置（原 two 留下、one 被删），随后在确认状态消费粘贴／滚轮，GREEN 证明删除的仍是最初审核的 two。
- 保存成功后读盘确认字段和稳定 ID；取消不落盘、删除默认取消、明确删除只移除配置；损坏库／外部修改不覆盖。测试加载取消、退出、晚到结果、原生终端 P、重复 Enter、创建不确定、Unicode 窄低屏、鼠标行／编辑／保存／打开，以及输入排空。

## 实际检查

| 检查 | 结果 |
| --- | --- |
| 最终 `go test ./...` | exit 0；1359 顶层／3136 含子测试 pass，186 顶层／243 含子测试 skip，0 fail；26 测试 package pass、6 无测试 package |
| 最终 `go test -race ./...` | exit 0；同为 1359／3136 pass、186／243 skip、0 fail，无 Go race 报告；不与早期通过相加 |
| 真实 Unix shell | 本轮新增夹具实际启动 sh，首条命令写入一次合成文件，随后原 shell 接受输入并正常 exit；模型另验新 Tab 和 Run 边界 |
| `go vet ./...`／`go mod verify` | exit 0；all modules verified |
| Windows amd64 产品／UI 测试构建 | exit 0；只是编译，未在 Windows 执行 |
| source limits／catalog `check --generated`／diff check | exit 0；339 条设计用例仍为 designed/not_run，未把局部通过回填整体验收 |

完整普通／race 运行使用既有隔离 PowerShell 7.5.4 夹具配置，未改动的 package 可复用缓存；本轮 UI／profiles 实际执行。最终普通／race 分别留逐项 JSON 与 stderr，早期通过／失败单列，不叠加覆盖。源码指纹为 1289 项 Git 可见 Go／根 module 文件，包含历史／实验代码，不等于全部是产品文件。

Windows 产品 SHA256 `cf7a67676f22573c2fd2bd1051c9da2675cb485b6d02d9859367a7919cfbbfb6`；UI 测试 exe `858b3ff8a01e680fadd2549b79b3bab63f00eeaf12a7a0ec01f8d17aacbae0b5`。这些是工作树验证构建，不是干净发布物。[证据索引](2026-12-15-terminal-profiles-evidence/index.json)记录原始／gzip 校验和、源码指纹与最终计数；二进制不入库。

## 委派与整合

两份 CodexSaver work packet（配置库实现、中文说明）请求分别在 51.821s／71.895s 失败，0／1 API calls，无可用补丁，Codex 接手实现。CLI 文档备用调用首先因网络解析失败，获准网络访问后以 `deepseek-v4-pro` 成功返回文档草稿；正文经过 Codex 审阅后采纳到 TERMINAL_PROFILES.md，并补充实际快捷键、目录优先级、一次执行／最近配置与平台边界。未采纳 worker 产品代码，也没有 worker 实际检查；全部产品实现、测试和最终检查由 Codex 完成。路由器曾将文档任务标记 write_tests；实际任务只有文档，没有将此称为已生成产品测试或测得成本节省。

## 范围限制

本轮没有操作用户真实配置／会话、Windows demo 或公开 release。真实 Unix 子进程和 macOS 模型不替代 Windows PowerShell 5.1／Windows Terminal／psmux 的本轮实机验证，真实 Agent 和完整桌面／输入／资源接受仍开放。首命令具有 shell 语义，显式 exit 等行为沿原 shell；不推断 Agent 就绪或对话恢复。不支持 iTerm2 全部配置项、像素一致、操作系统新窗口或批量启动。
