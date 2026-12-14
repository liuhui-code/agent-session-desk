# ADR-0072：可重建的 Windows 便携交付与固定启动入口

2026-11-28，已接受；关联 FL-001／016／017／018／019。细化 ADR-0070／0071。本轮目标是准备下一份实验性预发布包和验证交付链路，不宣称稳定版或完整发布接受。

## 决定

继续使用 ZIP 便携目录，不引入安装服务、后台检查、注册表默认关联或系统级字体安装。使用现有 psmux／ConPTY 候选字节，不升级终端后台。新的包带独立微软官方 Terminal 1.25.3131.0 x64 portable 分发目录，附原 NOTICE 和固定 tag 的 MIT 许可；官方 archive SHA256 固定为 `273d6f1502eca1b5bd95c43f5d4d7ec72cc503df340102f8659717e5bead3437`。这是包内显式宿主，系统安装及官方后台默认路径不变。

包内 `.portable` 与 `settings/settings.json` 固化英文 UI、普通 PowerShell `Terminal` 默认页、Consolas 10 和保留的窗口按钮。只写全新包目录；不复制日常机设置／测试脚本／启动示例／用户数据库或字体。普通 shell 使用 Windows 自带 PowerShell，不依赖开发机 PowerShell 7。`local-host.json` 用相对路径与固定 EXE 哈希，移动未使用的解压目录后仍可定位；相对宿主读取使用 os.Root，拒绝词法越界和链接逃逸，旧绝对路径配置保持兼容。

固定 `asd-launch.exe` 通过现有更新锁读取并校验 alpha.json 的当前入口／哈希；有未决 intent 则拒绝，提示显式 status／repair，不替用户重放。随后启动该程序，传递参数、标准流和退出码；它不持有终端、恢复数据库或消费任务。`Start.cmd` 用于双击启动，失败可见；`asd.cmd` 为 CLI。此入口不随程序槽替换，原程序 exe 仍可显式用于诊断／回退。选择入口与实际创建进程不是跨进程原子事务；最终 UI 仍由既有实例／更新门禁约束，不能声称启动版本和并发外部更新存在强原子绑定。

所有受支持 Windows 管理 CLI 与 UI 统一使用包内 backend/runtime/state/namespace 缺省；显式 backend／bundle 仍覆盖便携推断，调用者须同时明确其他作用域。版本／帮助／更新等离线入口保留各自合同。首次 UI 不自动创建 Run，不把内存末帧或元数据当作 Agent 对话恢复。

## 打包和代价

离线 Python 打包器只消费已验证的干净 Windows 程序、同提交固定 launcher、原生生成的 update 合同、固定 runtime、官方 Terminal ZIP 和许可集；校验产品 SHA／大小、VCS／平台、Go 模块许可集合及 runtime 哈希后生成新目录。保留官方 Terminal archive 全部文件，含其字体资源，但不安装到系统。磁盘包因此变大；固定 launcher 在工作台交接后退出，不增加常驻服务。内存结论仍需按实际测量范围报告。

ZIP 与独立 exe／asd-update.json／manifest／SHA256SUMS 共用同一程序字节，附原修改 psmux 的源码资产。全包升级与 ADR-0070 的仅程序同格式更新分别验收；后者不会替换 launcher 或 Terminal 设置。已有旧 Alpha 不自动获得新入口，不覆盖用户旧数据来伪造迁移。

## 验证及依据

按 TDD 保存入口切换／回退、错误哈希／未决 intent、移动宿主／链接逃逸、英文空工作区配置与 ZIP 越界的失败／复验。实际 Windows 新目录首开、普通 shell、重开、升级／回退另存[报告](../testing/results/2026-11-28-windows-portable-delivery.md)，不拿跨编译或模型替代原生流程。

Context7 已核对 [Terminal portable settings 实现](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalSettingsModel/FileUtils.cpp)、defaultProfile／new-tab profile；[官方外观设置](https://learn.microsoft.com/en-us/windows/terminal/customize-settings/appearance)规定 language。GitHub 官方固定 [Terminal 发行](https://github.com/microsoft/terminal/releases/tag/v1.25.3131.0)资产 digest 与实际下载哈希一致；许可原文保留在 third_party/windows-terminal/LICENSE。原创整体许可、完整依赖审计、全新无开发工具 Windows／其他版本、真实 Agent、完整资源与发布接受仍开放。

2026-11-28 用户明确授权 push 与公开可用版本；本轮沿用既定打包／固定依赖合同，重建包含 ADR-0074/0075/0076 的 Alpha 2，替换原未公开草稿附件。构建、实机、公开下载和在线更新分别留证，见[正式发布报告](../testing/results/2026-11-28-alpha2-public-release.md)；不提升稳定版或完整兼容接受。

2026-12-02 Alpha 4 准备：Windows 日常机离线，增加手动、完整 revision 绑定的 hosted Windows 候选构建，不连接日常机。实际 Windows exe 生成合同，固定 launcher 同源；旧 Alpha 3 runtime／许可／源码仅在摘要和实际模块集合匹配后复用。隔离 CLI fixture 验证 v11→v12、保留备份和旧版／仅程序跨格式拒绝，不代替桌面首开或有数据接受。workflow 只产 artifact，不创建 Release；现有 Verify／资源失败仍阻止本轮公开，不能通过新 workflow 绕过。版本、日志和实际结果见[准备记录](../testing/results/2026-12-02-alpha4-public-release.md)。

## 2026-12-03：CI checkout 的 Git 长路径前提

Alpha 5 首轮 Windows checkout 明确在 263 字符的已归档 Alpha 4 证据路径失败，未运行产品门禁；Linux 同提交成功。仅在 Verify Windows 和 portable 的隔离 runner 上、checkout 之前设置 Git core.longpaths=true，失败即停止。不删除／改名历史证据，不改注册表、用户宿主、产品路径检查、构建／资源／身份门槛。通过相同根目录的真实 checkout 和后续全门禁验证，失败日志见 [Alpha 5 记录](../testing/results/2026-12-03-alpha5-release.md)。该设置不等于产品任意长路径或 Windows 10 兼容接受。

依据：[Git for Windows 官方长路径说明](https://gitforwindows.org/git-cannot-create-a-file-or-directory-with-a-long-path.html)与[官方 FAQ](https://gitforwindows.org/faq)说明默认限制及 core.longpaths 的显式启用范围；不是产品文件系统能力承诺。Context7 的通用 Git 索引未覆盖 Windows 专项，按官方说明与实际失败日志核对。

## 2026-12-14：默认 v2 发布输入

Alpha 7 沿用离线合同及六附件，按 ADR-0098／0103 配套默认 v2 runtime。历史 Alpha 3 只作真实 v11 fixture；新 runtime／许可／源码作为显式 asset ID＋SHA256 绑定的未公开草稿输入，程序逐文件合同和模块 notice 集继续复核，源码 ZIP 另有固定摘要。原生合同、完整七场景资源和独立 Verify 不减少，另测实际 v2 shell／选择粘贴；最终公开前删除临时输入附件，发布后按准确资产 ID 与匿名下载复验。跨 runtime 仅程序更新继续拒绝。本轮[发布记录](../testing/results/2026-12-14-alpha7-release.md)保留失败与未完成项；流程变更不提升整体接受。


2026-12-14 草稿输入权限补正：只读 GITHUB_TOKEN 对未公开草稿资产实际返回 403。自动审批拒绝扩大 portable job 的仓库写权限，本轮保留 contents:read。发布者将该单一公开分发物的短时只读签名下载链接通过 dispatch 交付，runner 从 event 文件取值并先遮蔽日志，仅接受 release-assets.githubusercontent.com 的 HTTPS 链接，不接收账号或仓库写凭据。输入按 asset ID 和 SHA256 留证，签名链接不进入源码／证据；仍须通过固定源码 ZIP 和实际程序 runtime／模块合同校验。输入获取前置，链接过期、403、错摘要均早停；workflow 不创建 tag／Release 或公开资产。
