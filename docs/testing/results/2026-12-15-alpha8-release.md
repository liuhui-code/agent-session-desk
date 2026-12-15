# Alpha 8 发布记录

**已公开 [v0.1.0-alpha.8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8)**，Release ID 483188756，draft=false、prerelease=true，公开时间 2026-12-15 12:33:11 UTC。产品／注释标签固定 a1741d4ea855cea53ceb82a79fdf2dec55138bcd；六附件草稿和公开匿名回下载均匹配受测候选的大小／SHA256。[证据目录](2026-12-15-alpha8-release-evidence/)。

2026-12-15。用户明确授权将本地完成代码合入 main、普通 push 并发布下一个可用 GitHub 版本。本记录保留准备、首次失败与最终同源核验，不把历史失败改为通过。

## 发布准备

- 本地实现已在 main：`bb7e021f` 管理 d 持久删除，`9d1bf2f2` 通用只读 HTTP question 监听；其他缓存／shell 补全／预置／侧栏 + 改动同在 main，无需重复合并。
- 远端核对时 main 为 `0ac8fe0132ac23e3821c92e3e702d709a0e90144`，是本地 main 祖先；本地领先 8 个提交，远端未领先。仅普通快进推送，不强推。
- 已有公开 Alpha 7，无 Alpha 8 标签或 Release；选择 `v0.1.0-alpha.8`。先版本断言 RED（实际仍报 alpha.7），再更新产品版本。
- 固定公共 distribution 输入沿用准确提交 `9eacb1a95d208ec0f7d984c4c74dc542686947b5`，ZIP SHA256 `2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee`，runtime／源码／许可来源不变；不传个人配置、数据、凭据或短时下载 token 给 runner。
- 使用 `.github/workflows/verify.yml` 和 `windows-portable.yml` 正式门禁，后者 `contents:read`，保留固定 v2 原生功能、普通/native/race、完整短资源、版本及原生 update 合同、打包及迁移检查。CI 附件候选不等于已发布。
- [发布说明草稿](2026-12-15-alpha8-release-evidence/release-notes.md) 明确监听需配置、完整 GET 假设、只读边界、仅 POST permission 无审批发现能力及真实 CLI 尚未联调。不修改日常安装／demo。

## 验证状态

最终同源 CI、tag、六附件及匿名下载均已核验，见后续记录。实现阶段的本地 Go／race／vet／模块证据见 [HTTP 报告](2026-12-15-http-question-attention.md)，不替代本轮原生发布门禁。

## 首轮 Windows race 未通过

提交 `c6100f0c` 的 Verify run 49529076758，Linux success，Windows 普通 Go 测试 success，但 race 中 `TestManagementDRemovalRespectsRemappingAndDisabling/ctrl+d` 在 `session_d_bindings_test.go:12` 调用初始化 harness 时超出既有 3 秒等待。画面仍无 Session，尚未执行 remap／删除断言；日志没有 DATA RACE 报告。不能据此声称产品删除失败或放宽等待门槛。原始 race／summary 保留于证据目录。Windows store race 包用时 178.276 秒；是否由 runner 调度／IO 高负载导致，只是推测，现有失败输出没有 worker 状态／时序，尚未证实。

同一准确提交的 portable run 49529125226 已通过独立普通／race／原生门禁并进入资源检查；因此在不改代码、超时、命令或判定的前提下，仅对 Verify 的失败 Windows job 重跑一次，保留 Linux 成功和首轮 RED。重跑结果仍须实际成功，不能以 portable 代替独立 Verify。

## 候选说明纠正与夹具准备隔离

首轮 portable 成功后，发布者从打包路径源码检查发现，其随包 `README.md` 来源 `docs/WINDOWS_PORTABLE.md` 仍为 Alpha 7／旧 512 KiB 总预算和单连接描述，与 Alpha 8 产品不符。因此不公开该旧候选；更新随包说明为 Alpha 8、十后台连接、d 删除／s 停止、侧栏 +／P 及 HTTP question 配置／未实机联调边界，再以新准确提交重新执行正式门禁。未修改 runtime 输入或放宽任何发布检查。

同一修订将 Session d 按键测试中“已知活会话”的数据库准备移到 UI 启动之前，避免冷 SQLite 提交时间混入按键／删除回归的既有 3 秒等待；所有删除标记、视图撤销、Alt 候选和零后端重连断言保持。通用 harness 超时现在打印 sessions/listBusy/listErr/attentionBusy，便于未来区分 worker 失败和单纯等待。未修改产品功能、超时、测试命令或 gate。原调度／IO 归因仍未证实，不把准备隔离写成已确认的产品根因修复。

夹具准备隔离后，本地 `go test -race -count=10 ./internal/ui -run` 原 d 删除／Alt 撤权矩阵和 d／s 改绑用例通过（22.168 秒），原 3 秒等待与断言保持。旧候选大附件下载因不再用于发布而仅停止本轮精确 gh 进程，未结束任何产品／用户进程；已完成的旧原生／资源证据带 old-c6100 前缀保留，不计为新提交门禁。

旧 c6100 Verify 第二次尝试最终也失败，但失败点不同：`TestOutputWritersShareTheDatabaseLockAndRetainScopedOrder` 在 race 下返回 SQLITE_BUSY，未修改 Store 锁／busy_timeout，也未将其声称为已修复。该旧提交两次失败均保留，不计为最终通过。最终 a1741d4e 的全新 Verify run 49532875762 已原命令完整通过；portable 仍需独立完成。

## 最终同源门禁与候选字节

最终产品源 `a1741d4ea855cea53ceb82a79fdf2dec55138bcd` 已正常推送 main；`bb7e021f`、`9d1bf2f2` 均为祖先。[Verify 49532875762](https://github.com/liuhui-code/agent-session-desk/actions/runs/49532875762)、[portable 49533027334](https://github.com/liuhui-code/agent-session-desk/actions/runs/49533027334)、[命令专项 49533034552](https://github.com/liuhui-code/agent-session-desk/actions/runs/49533034552) 全部 success。未更改门槛、超时、测试命令或 CI contents:read 权限。

| 检查 | 实际结果与范围 |
| --- | --- |
| Linux Verify | 普通／race／vet／模块、固定 Tea／UV、目录及源码限制通过 |
| 两套 Windows 基础 | 各 unit 1396 顶层／3188 含子项 pass，70 顶层／103 含子项 skip；各 19 个记录命令 exit 0，race exit 0；skip 不计为原生通过 |
| 官方 psmux 原生 | 各 10 顶层／16 含子项 pass，fail／skip 0 |
| 源指纹 | 各 1388 个 Go／模块指纹前后相同；含历史参考文件，不等于 1388 个模块 |
| 两套短资源 | 各 7 场景、22 阶段、280 快照、7 正常清理；相同场景重复执行，不相加成独立覆盖 |
| 固定 v2 | portable 通过原生 shell 输入／历史／resize／重连及选择粘贴门禁 |
| 命令入口 | 12 顶层／27 含子项 pass，fail／skip 0；非所选 probe job 按条件 skipped |
| 迁移／打包 | 真 Alpha 3 受控停止 fixture 的 v11→v12，旧 15 表／v11 备份和配置字节保留；588 负载／589 ZIP 文件校验 |

两套资源实测 product SHA256 均为 `d58b31a8e653e9b2663a62f5dcbe54ddf7c64071199fab283d23d40bf43dfd3f`，与候选独立 exe／ZIP 内 asd.exe 同字节。资源用官方 psmux 3.4.0 与 system measurement host；固定 v2 功能另测，不宣称取得新十后台 v2／配置 HTTP 监听的完整资源预算、实体桌面／IME 或真实 CLI 接受。

观察缺口保留：portable 的 managed_total/private_bytes 完整观察样本为 managed-5/recovery-idle 0/12、managed-10/idle 11/12、managed-10/selected-output 0/12。Verify 对应 group 无此类缺项，但两套 population_complete 都为 false，不能推成全生命周期成本；其他指标以完整 analysis 为准，不用缺失填零。原始 summary／analysis／samples／events、测试和源指纹均归档。

最终 artifact 16876479143，55,733,570 字节，SHA256 `ef3a8fbbd40433fec10c6affa00aaa5313ac50b07a95404bbd0f940a6b31eca6`。本地 gh 大分段超时，连接器取得同一 artifact 文件；单流较慢后仅停止本任务精确写入进程，保留前缀续传。16 段中两段短读被拒绝，重取缺段后完整大小／SHA256 精确匹配，才提取并核验六附件。临时 URL 不进入仓库、证据或 workflow。

完整 ZIP 38,285,933 字节、SHA256 `82837b38eb680a55fc18e79a619df4ae757697826681c9a6fc87ee75e96b7d8a`；独立 exe 28,871,680 字节。更新合同所有 compatibility 字段与公开 Alpha 7 相同（metadata v12、UI v7，三文件 runtime 相同），不等于旧于 Alpha 7 能跨 runtime 仅程序升级。ZIP 内 README 已为 Alpha 8，写明取消 512 KiB、d 删除及 HTTP 配置／未真实联调边界，见 candidate-inspection.json。

## 标签与草稿

普通推送唯一注释标签 `v0.1.0-alpha.8`，对象 `f4f03951cc991707b68cc2609bf057b23bc18495` 指向准确 a1741d4e。草稿 Release ID 483188756，tag_name 为 Alpha 8、target 为 a1741d4e；HTML 的临时 untagged URL 不代表 Git 标签变化，未重复创建版本。六附件均 uploaded，服务端大小／digest 与候选一致；按实际 asset ID 回下载六附件，再验证完整 ZIP／合同／源／SHA256SUMS，与候选全等。正文逐字核对监听默认关闭／需配置、真实 CLI 未联调和仅 POST permission 的边界。

## 公开匿名复核与收尾

公开同一草稿，保持 prerelease=true、latest=false，不移动标签、不替换受测附件。无认证 GitHub API 确认唯一 Release ID、draft=false、公开时间、正文与注释 tag；无 Authorization 的 HTTP 下载全部六附件，分段检查 Content-Range／长度，完整 SHA256、ZIP 588 负载与候选全等。见 public-verification.json、published.json、draft-download.json 和 draft-inspection.json。网页抓取工具不支持该页，未把它当作浏览器视觉验收；公开 API 与实际文件下载分别验证。

发布后只同步 README、Feature Ledger、ADR 和实际报告／证据，产品与注释标签不再变化。未推送任何 force、未修改旧 Release、未替换用户日常 demo／安装／会话／设置或剪贴板。CI 原始 artifact 仍受留存策略限制；本目录保存选定原始证据及逐文件摘要，不声称完整永久云端留存。

HTTP 监听仅经模拟 HTTP／SQLite／UI／宠物和 CI 验证，默认关闭，配置与完整 GET 假设必须核实；真实 CLI 联调、权限发现接口、实体 Windows Terminal／IME、完整新资源预算、长稳及完整接受仍开放。仅 POST permission 不具备新审批发现能力。已记录旧源的时序／SQLITE_BUSY 故障不因最终成功被追认为永久修复。
