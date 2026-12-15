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
