# 2026-12-16：Profiles 实际渲染复现、布局与操作反馈

## 结果与来源

基线为本地 main `33f52aaa2a931c6e729d8cef3008724bcdfde134`。先用真实生产 `Model.View` 复现搜索文字消失／光标错行，再实现 [ADR-0122](../../adr/0122-profiles-layout-and-feedback.md)。本报告随修复提交；最终产品和测试文件的 SHA256 见[源码指纹](2026-12-16-profiles-layout-evidence/source-fingerprints.json)。未推送、发布或部署 Windows demo。

同一库含 14 条合成预置：长中文名称、数百字符 Windows 路径与命令，无私人终端数据。改前／改后各 64 帧：120×32、80×24、63×20、49×12、40×12、28×12、12×4、2×1，各覆盖列表、末项、新建、编辑四焦点、模拟保存错误。库原文一致，实际 ANSI／纯文本／光标分别归档；极小窗口编辑态在正常尺寸打开后缩小，避免把不可见入口当作可用操作。

| 场景 | 同尺寸、同数据的前后对照（左旧右新） |
| --- | --- |
| 列表 63×20 | [PNG](2026-12-16-profiles-layout-evidence/063x20-list.png)／[SVG](2026-12-16-profiles-layout-evidence/063x20-list.svg) |
| 编辑首命令 49×12 | [PNG](2026-12-16-profiles-layout-evidence/049x12-edit-2.png)／[SVG](2026-12-16-profiles-layout-evidence/049x12-edit-2.svg) |
| 新建 80×24 | [PNG](2026-12-16-profiles-layout-evidence/080x24-new.png)／[SVG](2026-12-16-profiles-layout-evidence/080x24-new.svg) |
| 保存错误 28×12 | [PNG](2026-12-16-profiles-layout-evidence/028x12-save-error.png)／[SVG](2026-12-16-profiles-layout-evidence/028x12-save-error.svg) |

这些图来自实际 View 的 ANSI 单元格投影，SVG 声明 Menlo／PingFang SC／monospace，本机 Quick Look 生成 PNG，随后只移除空白尾部；不是手绘样稿，也不是 Windows Terminal 截图。字体回退由本机决定；跨平台字体、字形连接、实体鼠标和 IME 不在本地图片的证明范围。原始数据比图片更精确，见[证据索引](2026-12-16-profiles-layout-evidence/index.json)。

## 根因与修复

- 原搜索框有边框，实际三行，`profilesFrame` 却把它放进一个字符串元素，最终 `fitFrame(...,1)` 只留下上边框；输入文字被裁掉，光标另加框内偏移，落入首个结果行。120×32、49×12、28×12 的搜索回归均 RED。已移除嵌套框，搜索为一条实际行；布局一次生成渲染、光标及命中矩形。
- 原标题、字段、详情、按钮各按字符串条数裁切；Save 焦点没有字段光标行，短屏视口回到顶部，缺少明确保存控件。现在新建／编辑标题区分，字段按完整标签＋输入对滚动，固定标题／状态／Save／快捷键。Save 和 Open 有独立范围，框线、Esc 说明和旁侧留白不会提交；只读库不显示编辑光标，极小窗口滚轮不改变隐藏选择。这三个边界另有独立 RED→GREEN。
- 原长详情硬截，没有省略标记；固定文案也可能截断。现在数据按 Unicode 单元格宽度省略，窄窗计数、默认目录与操作提示使用完整短文案。编辑仍走原生 textinput 横向滚动和既有 keycap 显示投影，值与逻辑光标不改。低于 28×12 显示尺寸与 Esc 返回，无隐藏提交或编辑；缩小保留草稿。
- 原新增也显示 Edit；保存／移除共用 Preset saved，移除进度可能显示 Opening；取消确认仍留警告；编辑 notice 全部按错误呈现。现在分别显示新建、编辑、处理中、保存成功、移除成功和错误。字段校验复用库 validator，聚焦首个无效字段，修改后清除旧校验提示；I/O 失败保留草稿，损坏加载只读，外部修改仍拒绝覆盖。
- 补查实际主题切换：Profiles 不在 `restyleUI` 的活动输入更新列表，框与输入会出现不同主题。独立 RED 后补入搜索和编辑输入，保持原值、位置和焦点。

所有新增布局数值位于 `design_tokens.go`，`styles.go` 组合既有色板；没有更换依赖、全局主题或终端 runtime。P 的管理入口／终端原生输入、新产品 Tab、首命令仅一次与重连不重放保持；启动服务与持久库逻辑未改，`profiles_launch.go` 只区分移除进度文案。

## 回归与开发过程

新增搜索光标行、实际内容／鼠标矩形、末项可见、成对视口、Save 焦点、窄窗固定文案、长字段与中文／keycap／组合字符逻辑位置、空库／无匹配、错误保留草稿、验证聚焦、主题输入同步、按钮外点击不保存、键盘前进／回退／明确保存等回归。保留旧 Profiles 启动／外部修改／不确定结果／输入排空和原生 P 测试；完整套件另覆盖 P 的确认 Enter repeat、被动观察与原 Run 重连零输入，以及真实 Unix shell 首命令一次和后续输入。

关键 RED 原文与最终 GREEN 分开归档。开发中有两处测试自身修正，不能算产品失败：旧极小窗口测试假定 Ctrl+E 总能打开表单，随后 Esc 关闭列表导致空指针；改为先正常打开草稿再缩小，原宽高／光标／隐藏启动断言保留。新增固定文案测试首次把搜索占位符自带的 `…` 也当成裁切，导致定向及完整普通／race 的同一个断言失败；修正为独立检查计数与非输入文案，保留旧失败日志，最终重跑。没有延长三秒截止、跳过失败测试或放松输入／Run 断言。

## 最终本地验证

最终完整计数、命令与二进制摘要由[证据索引](2026-12-16-profiles-layout-evidence/index.json)记录；重复执行不叠加为覆盖。

| 检查 | 结果 |
| --- | --- |
| 最终 Profiles 定向（含实际 View 导出） | exit 0；27 顶层／48 含子测试 pass，0 fail／skip |
| 最终 `go test ./... -count=1` | exit 0；1403 顶层／3221 含子测试 pass，191 顶层／248 含子测试 skip，0 fail；27 测试 package pass，6 无测试 package |
| 最终 `go test -race ./... -count=1` | exit 0；同为 1403／3221 pass，191／248 skip，0 fail，无 Go race 报告；不与早期运行相加 |
| `go vet ./...`／`go mod verify` | exit 0；all modules verified |
| Windows amd64 UI 测试程序交叉构建 | exit 0；仅构建，未执行 |
| source limits／catalog `check --generated`／diff check | exit 0；339 设计用例仍 designed/not_run，未回填为 Windows 接受 |

使用 Go 1.27.4 与仓库固定模块。本地完整测试保留 248 项平台／环境／显式条件 skip（含导出器的 opt-in），不是本轮 Windows 实机测试。HTTP 模拟监听只为既有回归启用本机 loopback，无真实 CLI 联调。

## 复现与仍待验证

`ASD_PROFILES_RENDER_DIR=/tmp/profiles-frames go test ./internal/ui -run '^TestProfilesExportRenderedFrames$' -count=1` 可导出当前版本的 64 帧。归档每行含原文件名和完整 frame，可解包后用证据目录的 `render_frames.py BEFORE AFTER OUTPUT` 重建 SVG；macOS `qlmanage -t -s 1600 -o PREVIEW_DIR OUTPUT/*.svg` 后，脚本追加 PREVIEW_DIR 参数可截去方形缩略图空白。投影不替代生产渲染回归；测试直接检验 `Model.View` 和布局命中。

用户已确认 Windows 实机暂不可用，本轮未尝试更新 demo。后续应在 Windows 10／实际宿主上记录版本、实际字体（如 Cascadia Mono／Consolas）、缩放与网格，用同一库验证 P→搜索→末项→编辑／新建→失败／保存→启动，再检查中文 IME、真实鼠标命中、键盘焦点、默认 shell 和真实 Agent。Windows 交叉构建不能证明这些通过。原生 + 宿主接入仍按 ADR-0121 未交付。

CodexSaver 的只读反馈复核与中文说明 work packet 均未返回可用结果，已停止等待并由 Codex 接手；没有采纳 worker 补丁或 worker 检查结果。本轮未收到可核验的模型回执／API 调用计数，不能声称实际模型或测得节省。全部最终实现、文档与验证由 Codex 完成。
