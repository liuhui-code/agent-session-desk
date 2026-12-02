# Alpha 5 发布记录

**已公开 [v0.1.0-alpha.5](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.5)**，Release ID 466647304，prerelease=true，公开时间 2026-12-02 17:19:10 UTC（北京时间 12-03）。产品／launcher／标签固定提交 `a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8`。六附件服务端、草稿回下载、公开匿名下载大小及 SHA256 均一致。

2026-12-03。用户授权合入／普通推送 main 并公开新预发布。初始本地干净 `cf39a5c` 已在 main，远端 `4aded99f22c6aff75484a5cc105a6e59d22842a8` 是其祖先，七个本地提交待推送；无其他改动。远端最新公开预发布 Alpha 4，Alpha 5 标签／Release 未占用。

候选 `v0.1.0-alpha.5`；版本识别先 RED→GREEN。沿用原 Verify 与 windows-portable 全门禁流程，精确 revision、干净构建、Windows 原生合同与全部短资源标准不降低；同提交产品／launcher、原生更新合同及固定分发输入才可打包。不连接／修改 Windows 日常机、数据库、项目文件或 Agent 会话。

本次新增功能来自原七提交，见[候选发行说明](2026-12-03-alpha5-release-evidence/release-notes.md)。metadata 继续 v12，相对 Alpha 4 无 schema 迁移；相对 Alpha 3 的 v11→v12 限制保留。Windows 实体 Ctrl+V／Enter／Markdown／提醒／退出冻结／宿主滚动条／原地更新窗口链和资源未验，不能借 CI 发布升级结论。

以下保留准备阶段的原始记录，当时尚未创建标签或公开 Release；最终 main／tag／运行／六附件和独立下载核验见后文。原始回执位于[证据目录](2026-12-03-alpha5-release-evidence/)。

API 约定由 Context7 核对 [GitHub Releases](https://docs.github.com/en/rest/releases/releases)／[Release assets](https://docs.github.com/en/rest/releases/assets)：先新建 draft＋prerelease、上传核对 state/size/digest，再公开精确 Release ID。不覆盖旧标签／附件／Release，失败先核对远端再决定恢复，不以盲目重跑掩盖失败。

## 首轮 CI 与环境修复

初次推送 `b8cbcf1` 的 Verify [46929248377](https://github.com/liuhui-code/agent-session-desk/actions/runs/46929248377)：Linux 全部检查 success；Windows 在 checkout failure。portable [46929253025](https://github.com/liuhui-code/agent-session-desk/actions/runs/46929253025) 同样尚未进入构建／测试。Git 2.56.1.windows.1 无法创建历史证据 recent-dirs 文件；在实际 runner 根 `D:\a\agent-session-desk\agent-session-desk\` 下总长 263 字符，明确报 Filename too long。

按 ADR-0072 补充在两个 Windows job 的 checkout 前设置 Git core.longpaths=true，退出码非零仍立即失败；只改隔离 runner Git 配置，不删历史证据或放松产品门禁。保留 LF 归一化 [原日志](2026-12-03-alpha5-release-evidence/portable-attempt1-checkout.txt)与[首轮状态](2026-12-03-alpha5-release-evidence/verify-attempt1-jobs.json)。不能盲目重跑相同已知失败；新提交从完整现有门禁重新开始。

包内 README 源为 docs/WINDOWS_PORTABLE.md，本轮同步为 Alpha 5、两字段新建、Ctrl+V／Enter／提醒边界及 U 更新操作，再选最终文档提交构建。此前 ca3e37b 的 checkout 已实际 success；其候选在发布前由此新提交取代，不将中止／旧字节结果算最终通过。

## 最终门禁与原生候选

最终 [Verify 46930147599](https://github.com/liuhui-code/agent-session-desk/actions/runs/46930147599) 与 [portable 46930156665](https://github.com/liuhui-code/agent-session-desk/actions/runs/46930156665) 均 **success**，精确源为 a42d6ef。ca3e37b 的较早候选因包内说明更新被取代，非发布资产；中止记录保留。未 force、未删除历史证据、未修改产品路径守卫或降低测试／资源标准。

| 检查 | 实际结果 | 证据／边界 |
| --- | --- | --- |
| 版本与发布工具本地回归 | Alpha 5 标识 RED→GREEN；七项发布工具测试通过 | version-red/green、release-tools；不是 Windows 执行 |
| Linux Verify | ordinary、race、vet、模块、source-limit、catalog 和 CI 工具检查通过 | final-verify-jobs.json；不编造未输出的逐项数量 |
| Windows ordinary | 两次独立运行各 913 顶层／2108 含子测试通过；40 个环境／helper 等 skip（38 顶层） | final-verify-unit.jsonl、两份 test-counts.json；不能称零跳过 |
| Windows 其他原生检查 | race／vet／模块／500 行／catalog／实际构建及 config／metadata／killed-writer／exit 门禁全部 exit 0 | 两份 native-summary.json；race 是文本，只报告命令通过 |
| 独立真实 psmux | 各九顶层／15 含子测试通过，无 skip | 两份 psmux.jsonl；不等于目标 Agent 实体兼容 |
| 原生短资源 | 两次各七场景、22 阶段、280 快照、七次正常清理、无剩余 owned process／强制清理 | 两份 resource-summary/table；保留观察缺口 |
| 本地干净 Windows 交叉构建 | a42d6ef、windows/amd64、clean，编译通过 | cross-build.json/info；未执行、未作为附件 |
| Windows 原生构建及打包 | clean 产品与 launcher，同提交；真实程序生成更新合同；299 ZIP 文件／298 负载核验 | native build-info、candidate-verification.json |
| 原生 v11→v12 兼容 fixture | 真 Alpha 3 启动并停止一份隔离 shell，迁移后 15 张旧表记录保持、v11 备份保留；旧版／旧 updater 拒绝新格式，配置字节未重写 | native-cli/result.json、commands.json 及 stdout/stderr；不是活 Run 跨目录或 Agent 对话恢复 |

40 项 skip 原因逐项保存在 native-skips.json，包括显式 native update 环境未设置的 TestWindowsNativePortableUpdateRollbackAndKilledTransaction，以及真实 form／桌宠需要专用 bundle／交互桌面的测试；不能把这些当成本轮执行通过。UpdateCrash 等 child-only helper 的跳过另有明确原因。原生 CLI 兼容 fixture 和真实 psmux 九项是另外实际执行的证据。

资源配置仍为 120×32／2000 历史、100 行/秒×256 字节×25 秒、3 秒预热／12 秒采样及原 >=2000 行门槛。两套 source-before/source-after 指纹相同。完整观察覆盖缺口保留在表和原始分析中，不用零补值；这些是短期过程预算，不是完整生命周期 CPU／RSS、长稳或用户宿主滚动条的接受。

native 资源阶段实际程序 SHA256 与发布独立 exe **相同**：`373fe12b3cbf17c25ddca1a4197278c96732ee44be6f1da58cef177d79e03ee6`。实测后未为改显示版本重建字节。浅 checkout 无旧 tag，原生 `go version -m` 的主模块为 `v0.0.0-20261202165714-a42d6ef47a1e`；实际 `asd version` 是 `Agent Session Desk 0.1.0-alpha.5 a42d6ef`，probe／合同 revision 一致、dirty=false。本地交叉构建可见不同 tag 集合，主模块伪版本／字节可能不同，单列摘要，不冒充原生发布物。

## 公开发布与下载核验

远端 main 在创建标签前再次核对为精确源 a42d6ef，Alpha 5 标签／Release 均未占用。新建注释 tag 后普通推送，核对注释对象指向上述源；然后创建唯一草稿 ID 466647304、prerelease=true。上传六份资产，state=uploaded、size、API SHA256 digest 与本地候选一致；再按精确 asset ID 回下载草稿六附件全部匹配，才公开同一 Release ID。没有覆盖旧标签、旧 Release 或旧附件。

公开后使用**无 GitHub 认证的 Python HTTP 请求**独立检查 main、tag、draft=false／prerelease=true 和公开时间，再下载六资产逐一验证大小／SHA256，见 [public-verification.json](2026-12-03-alpha5-release-evidence/public-verification.json)。完整 ZIP **35,963,854 字节**，SHA256 `80a2e595cddc5a0969c8768665db9177661965f0dfc4f1c709c8c76ac6dfdc5f`；[六附件清单](2026-12-03-alpha5-release-evidence/assets.md)和[实际发行说明](2026-12-03-alpha5-release-evidence/release-notes.md)可复核。

原生 Alpha 4 合同先以其已公开 SHA256 验证，再与本次原生 Alpha 5 合同逐项比较，metadata v12、UI v7、其余 v1 与三份 runtime 指纹完全相同，见 compatibility-and-native-byte-check.json。这只支持现有同格式更新合同；Alpha 4 的旧界面不会自动出现 U，须先获得本版程序（可按显式 CLI 合同或完整 ZIP）。Alpha 3 v11→v12 仍不能仅程序更新，不能手填兼容声明绕过。native-cli 中 alpha4-history 是验证器沿用的历史标签，本轮实际程序已由 version/probe 核对为 Alpha 5。

发布后仅追加 README／说明／证据到 main；产品、工具和 workflow 不再改变，tag 固定 a42d6ef，不移动。未修改 Windows 日常安装、默认设置或会话；没有向用户安装／部署新版本。

## 证据保留与待验

仓库保留两套原生摘要、实际计数、选定完整 Go 日志、资源统计表、原生 CLI 回执、首次 checkout 失败、公开／草稿回执及验证脚本。下载的完整原始 artifact 在 `/private/tmp/asd-alpha5-20261203/`，两份 downloaded-evidence-index.json 记录原始字节摘要；仓库选定文本归一化为 UTF-8／LF／去行尾空白后独立记录摘要。原 artifact 留存期到 2026-12-16，不当作永久保留承诺；大体积原始分析与受控 fixture 数据库不再复制到深层仓库路径。验证脚本保存为 .py.txt，交叉构建 raw build-info 另存 base64，原生原始 build-info 摘要见下载索引，不把可读投影当原始字节。

Windows Server 2025 CI 的受控窗口／ConPTY、合成输入和替身，不是用户 Windows Terminal／真实 Agent 实体反馈。Ctrl+V／Enter、行内 Ctrl+单击、推断表单准确率、Agent 退出后原 shell 继续交互、最右侧宿主滚动条、原地更新窗口交接／公网下载／RSS、IME 和长稳继续待验；用户已确认 Ctrl+C 可用，本版未宣称现场 Ctrl+C 修复。未签名，公开预发布不升级稳定版、完整许可或兼容接受。
