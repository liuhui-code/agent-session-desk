# Alpha 5 发布记录

2026-12-03。用户授权合入／普通推送 main 并公开新预发布。初始本地干净 `cf39a5c` 已在 main，远端 `4aded99f22c6aff75484a5cc105a6e59d22842a8` 是其祖先，七个本地提交待推送；无其他改动。远端最新公开预发布 Alpha 4，Alpha 5 标签／Release 未占用。

候选 `v0.1.0-alpha.5`；版本识别先 RED→GREEN。沿用原 Verify 与 windows-portable 全门禁流程，精确 revision、干净构建、Windows 原生合同与全部短资源标准不降低；同提交产品／launcher、原生更新合同及固定分发输入才可打包。不连接／修改 Windows 日常机、数据库、项目文件或 Agent 会话。

本次新增功能来自原七提交，见[候选发行说明](2026-12-03-alpha5-release-evidence/release-notes.md)。metadata 继续 v12，相对 Alpha 4 无 schema 迁移；相对 Alpha 3 的 v11→v12 限制保留。Windows 实体 Ctrl+V／Enter／Markdown／提醒／退出冻结／宿主滚动条／原地更新窗口链和资源未验，不能借 CI 发布升级结论。

当前为发布准备记录，尚未创建标签或公开 Release；后续在本报告追加准确 main／tag／运行／六附件和独立下载核验。原始回执位于[证据目录](2026-12-03-alpha5-release-evidence/)。

API 约定由 Context7 核对 [GitHub Releases](https://docs.github.com/en/rest/releases/releases)／[Release assets](https://docs.github.com/en/rest/releases/assets)：先新建 draft＋prerelease、上传核对 state/size/digest，再公开精确 Release ID。不覆盖旧标签／附件／Release，失败先核对远端再决定恢复，不以盲目重跑掩盖失败。
