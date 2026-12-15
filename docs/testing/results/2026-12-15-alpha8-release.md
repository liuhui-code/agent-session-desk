# Alpha 8 发布记录

2026-12-15。用户明确授权将本地完成代码合入 main、普通 push 并发布下一个可用 GitHub 版本。本记录初始为准备状态，门禁及附件核验完成后更新，不将准备状态记为公开成功。

## 发布准备

- 本地实现已在 main：`bb7e021f` 管理 d 持久删除，`9d1bf2f2` 通用只读 HTTP question 监听；其他缓存／shell 补全／预置／侧栏 + 改动同在 main，无需重复合并。
- 远端核对时 main 为 `0ac8fe0132ac23e3821c92e3e702d709a0e90144`，是本地 main 祖先；本地领先 8 个提交，远端未领先。仅普通快进推送，不强推。
- 已有公开 Alpha 7，无 Alpha 8 标签或 Release；选择 `v0.1.0-alpha.8`。先版本断言 RED（实际仍报 alpha.7），再更新产品版本。
- 固定公共 distribution 输入沿用准确提交 `9eacb1a95d208ec0f7d984c4c74dc542686947b5`，ZIP SHA256 `2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee`，runtime／源码／许可来源不变；不传个人配置、数据、凭据或短时下载 token 给 runner。
- 使用 `.github/workflows/verify.yml` 和 `windows-portable.yml` 正式门禁，后者 `contents:read`，保留固定 v2 原生功能、普通/native/race、完整短资源、版本及原生 update 合同、打包及迁移检查。CI 附件候选不等于已发布。
- [发布说明草稿](2026-12-15-alpha8-release-evidence/release-notes.md) 明确监听需配置、完整 GET 假设、只读边界、仅 POST permission 无审批发现能力及真实 CLI 尚未联调。不修改日常安装／demo。

## 验证状态

准备中；准确提交、run、tag、六附件和匿名下载验证完成后追加。实现阶段的本地 Go／race／vet／模块证据见 [HTTP 报告](2026-12-15-http-question-attention.md)，不替代本轮原生发布门禁。

## 首轮 Windows race 未通过

提交 `c6100f0c` 的 Verify run 49529076758，Linux success，Windows 普通 Go 测试 success，但 race 中 `TestManagementDRemovalRespectsRemappingAndDisabling/ctrl+d` 在 `session_d_bindings_test.go:12` 调用初始化 harness 时超出既有 3 秒等待。画面仍无 Session，尚未执行 remap／删除断言；日志没有 DATA RACE 报告。不能据此声称产品删除失败或放宽等待门槛。原始 race／summary 保留于证据目录。Windows store race 包用时 178.276 秒；是否由 runner 调度／IO 高负载导致，只是推测，现有失败输出没有 worker 状态／时序，尚未证实。

同一准确提交的 portable run 49529125226 已通过独立普通／race／原生门禁并进入资源检查；因此在不改代码、超时、命令或判定的前提下，仅对 Verify 的失败 Windows job 重跑一次，保留 Linux 成功和首轮 RED。重跑结果仍须实际成功，不能以 portable 代替独立 Verify。

## 候选说明纠正与夹具准备隔离

首轮 portable 成功后，发布者从打包路径源码检查发现，其随包 `README.md` 来源 `docs/WINDOWS_PORTABLE.md` 仍为 Alpha 7／旧 512 KiB 总预算和单连接描述，与 Alpha 8 产品不符。因此不公开该旧候选；更新随包说明为 Alpha 8、十后台连接、d 删除／s 停止、侧栏 +／P 及 HTTP question 配置／未实机联调边界，再以新准确提交重新执行正式门禁。未修改 runtime 输入或放宽任何发布检查。

同一修订将 Session d 按键测试中“已知活会话”的数据库准备移到 UI 启动之前，避免冷 SQLite 提交时间混入按键／删除回归的既有 3 秒等待；所有删除标记、视图撤销、Alt 候选和零后端重连断言保持。通用 harness 超时现在打印 sessions/listBusy/listErr/attentionBusy，便于未来区分 worker 失败和单纯等待。未修改产品功能、超时、测试命令或 gate。原调度／IO 归因仍未证实，不把准备隔离写成已确认的产品根因修复。

夹具准备隔离后，本地 `go test -race -count=10 ./internal/ui -run` 原 d 删除／Alt 撤权矩阵和 d／s 改绑用例通过（22.168 秒），原 3 秒等待与断言保持。旧候选大附件下载因不再用于发布而仅停止本轮精确 gh 进程，未结束任何产品／用户进程；已完成的旧原生／资源证据带 old-c6100 前缀保留，不计为新提交门禁。
