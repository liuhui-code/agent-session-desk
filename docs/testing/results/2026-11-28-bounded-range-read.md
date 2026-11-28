# 有界屏幕／回滚范围读取

2026-11-28，源码基线 154d1ee。关联 [ADR-0076](../../adr/0076-bounded-screen-range-read.md)、FL-005／007／012／015、FR-04／06／09 与 TC-READ-001（004／008 的连续游标门槛保持未实现）。本轮实现、本机检查及 Windows 模型／真实后台定向验证已完成；完整产品接受保持开放。

## 范围

新增 read --start-line S --end-line E 的显式两端包含范围，屏幕顶部为 0，负数指向后端保留历史。坐标 -2000..1999，跨度最多 2000 行，文本最多 64 KiB。现有 read --lines N 行为不变；它从上方 N 行历史到屏幕底部，不保证恰好返回 N 行。新路径捕获前后复验原发现记录／Pane，不更改输入、尺寸、焦点或进程生命周期。

requested_range 仅表示本次请求坐标；保存记录／send 来源仍是快照局部行号。没有新数据库／输出格式或依赖版本，没有新常驻组件。历史裁剪、持续输出／resize 的非原子边界和 complete=false 继续保留。

## TDD 与本地检查

按后端缺失 CaptureRange、Manager 缺失 ReadRange、CLI 不认识 --start-line 三个真实行为分别 RED→GREEN。测试不以新方法能编译代替行为；最终补充非法极值、原身份／元数据改变、64 KiB／UTF-8、超请求行数、原存储离线读取和 CLI 前置拒绝。

首轮 go test ./... 仅既有 TestFailedTerminalHandshakeReturnsNilConnection 在受限沙箱绑定本机 TCP 时被拒绝，其余包通过；该失败保留，不通过删除测试或更改产品解决。在允许本机 loopback 的执行边界复验后，最终 go test ./...、go test -race ./...、go vet ./...、go mod verify 全部成功；未变包可使用缓存。原失败保留在 [all.txt](2026-11-28-bounded-range-read-evidence/all.txt)，最终结果另存 [all-final.txt](2026-11-28-bounded-range-read-evidence/all-final.txt) 与 race／vet／modules，不将两轮累加为新用例数量。

## Windows 原生执行

采用隔离目录、既有固定运行库和合成 CLI，不覆盖日常安装。第一次原生驱动在 New 阶段同时设置 --backend 与 --terminal-bundle，被产品正确拒绝；尚未创建 Run 或输入，私有镜像为零。修正驱动只使用一个运行库选择来源，不修改产品守卫。见 [native-red.json](2026-11-28-bounded-range-read-evidence/native-red.json)。第一次 backend 测试程序的哈希未保留，不套用最终程序指纹；后续只修正测试驱动的 bundle 选择和控制命令目标。

真实 Agent、完整实体键盘／Windows Terminal 画面、长期 RSS 与连续输出游标均不在本轮接受范围。339 项 catalog 的 designed／not_run 基线不变。

## 最终原生结果与交付边界

Windows 10.0.19045，控制器 PowerShell 5.1.19041.6456。本轮真实运行 psmux 开发候选 SHA256 ff9d8893ecc53ac5caca3bae0146d75ebcaf2cf7edc4abf9d87578469fb7b16b，ConPTY／OpenConsole 沿用固定 bundle；没有更新依赖或把它当作官方发行物。新产品 SHA256 `3f4994dfa3104b7b959a3b85dcd89da268a385d3463b6833420895e3f98577ac`，build info 为基线 154d1ee 工作区 modified=true，属于诊断字节。

使用上一轮诊断程序 673a963c… 作为旧产品的 [原生 RED2](2026-11-28-bounded-range-read-evidence/native-red2.json)：实际创建两个 Run、读取历史／屏幕／交界后，在 CLI --start-line 参数处被旧程序拒绝。该轮保留故障，正常后端回收后私有镜像为零。它不是新范围行为失败，也不是干净发布构建。

同一个修正后的 backend 测试程序配合新产品获得 [原生 GREEN](2026-11-28-bounded-range-read-evidence/native-green.json)，1 顶层通过，零失败／跳过。两个合成 fixture 各通过一次 literal SendText 填充 80 条编号输入；这些是测试种子，不是 read 的副作用。独立 JSONL 确认原 PID 3228／22896 各收到 RANGE_A_000..079／RANGE_B_000..079，读取前后仍各 80 条，见 [fixture-journals.json](2026-11-28-bounded-range-read-evidence/fixture-journals.json)。原进程 handle 保留至正常 Stop 后观察结束，不靠 PID 重查推断退出。

真实后端断言历史 -10..-1 为 10 行、当前屏幕 0..3 为 4 行、跨界 -2..1 为 4 行；跨界正文等于历史末两行加屏幕前两行，且没有另一会话内容。两次 CLI 读取无新输出时返回相同非空正文，保持原 Session／Run、requested_range=-2..1、快照局部行号 1..5（含末尾 LF 空行）及 complete=false；每次结果都能离线 output 查回。原 --lines 60 仍读到最后编号且不新增 requested_range 字段。见 [range-observations.json](2026-11-28-bounded-range-read-evidence/range-observations.json)。

另行执行 Windows 后端 3 顶层／10 含子项、CLI 2／2、Manager 2／2、Session 1／1，即模型／文件共 8 顶层／15 含子项通过，零失败／跳过。它们是 [models.json](2026-11-28-bounded-range-read-evidence/models.json)，与前面的 1 个真实后台场景分列，不能冒充 Windows Terminal GUI 或实体键盘验证。

最终 [audit.json](2026-11-28-bounded-range-read-evidence/audit.json) 保存实际文件哈希、系统版本、两份独立输入计数与私有测试镜像零。两个原 Run 通过产品 stop 正常结束，无强制产品／夹具终止；本轮没有计划任务、剪贴板 API 或桌面输入。Go 变更文件、程序／测试／运行库和驱动指纹见 [fingerprints.json](2026-11-28-bounded-range-read-evidence/fingerprints.json)，原始 Windows JSON／日志仅将 home 路径脱敏并保留原 SHA256。本机 cli-red.txt 仅展开制表符以通过 Git 空白检查，原始 SHA256 也单列保留。

生产源码物理行数检查、catalog check --generated 和 git diff --check 通过。没有执行新的全进程 RSS／长稳实验；有界采集与无新常驻进程是实现约束，不作为测得的资源接受。Unix tmux 未在本轮执行，连续游标相关 TC-READ-004／008 保持开放。

本轮功能、ADR、接口／适配说明与实际证据在同一本地 Git 提交保存；不自动 push、更新日常 Windows 安装或公开 Alpha。
