# Windows v2 原生程序状态测试包

本包来自干净普通构建 `afefe4c39074591b6d416d47973c6372e2cf938d`，没有实验构建tag。用于本轮功能验收，不是正式发行或整体兼容性接受。

双击 **Start.cmd** 打开工作台；不需要 WSL、Go、PowerShell7 或单独安装 psmux。首次为空工作区，管理焦点按 n 新建普通PowerShell，N 可填名称和可选CLI命令。F6 切管理／终端焦点，Alt+J/K、Alt+1～9 切会话，Ctrl+S 显隐侧栏；管理焦点 q 正常退出。关闭工作台保留后台Run，再开同一目录接回。

本轮接通原生parser→v2→侧栏状态：程序明确报告working时转圈，blocked时!，明确idle/done为空闲标记；底行显示来源状态。固定Codex0.173.0已经在隔离Windows／本地受控模型中通过working→提问→显式回答→完成。普通不发状态信号的CLI仍为unknown或近期终端输出活动，静默和shell存活不证明Agent idle/ready。提醒只导航，不批准、不回答。复制保留原生高亮；Ctrl+C复制、Ctrl+V粘贴遵循现有原生输入。

这是包含新runtime的完整旁置包，不能将exe单独覆盖旧安装，不自动搬迁旧data或后台Run。旧demo和会话保留原目录使用。更新器仍拒绝跨runtime的仅程序更新；不要修改alpha.json或跳过hash检查。所有新功能只归给实际支持它的新runtime。系统ConPTY对照未收到OSC7501，本包使用原有固定ConPTY SDK并已通过原生链路。

原生psmux SHA256：`1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`。三份terminal-runtime不可单独替换。psmux-source.zip、psmux-source-manifest.json和licenses保留准确修改源和MIT归属；Cargo.lock未升级。fixed源码343份与实际Windows编译输入一致。完整parser测试所需的额外固定上游测试输入恢复说明见仓库ADR-0103和tools/experiments/psmux-program-observation。

Start.cmd默认Anya桌宠；直接asd.cmd可用管理CLI，或显式--pet。data是本安装私有元数据／偏好／运行目录，不要随问题报告公开。terminal-host是本包独立Windows Terminal及设置，不改系统Terminal。manifest.json覆盖初始118份负载；运行后的data和用户设置不重写进初始清单。

完整来源、RED/GREEN、WindowsUI540/1446（12条件跳过）、真实Codex和剩余边界见仓库docs/testing/results/2026-12-13-program-observation.md及ADR-0103。桌面点击和实际交付状态以该报告最后记录为准。长期资源、所有Agent、全IME／鼠标及发行接受保持独立。
