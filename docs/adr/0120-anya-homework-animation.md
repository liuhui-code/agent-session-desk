# ADR-0120：阿尼亚 RUN 使用有界写作业循环

2026-12-16，已接受／源码实现。用户在跑步与写作业之间明确选择伏案写作业。关联 FL-015／FL-018／FL-020、FR-14，补充 ADR-0078／0105；测试和交付见[实际报告](../testing/results/2026-12-15-anya-homework.md)。

## 决定

- 仅 Anya 的 RUN 使用新增透明四帧；空闲眨眼、WAIT／WAIT? 姿态和角标继续使用原四姿态，猫保持既有行为。四帧素材的角色、出处、SHA256 与完整生成提示见[来源](../../internal/pet/assets/ANYA_WORKING_PROVENANCE.md)。
- RUN 相位模四循环。同 Kind 的观察更新保留相位；进入／离开 RUN（含空闲观察过期）重置。注意事项优先级、鲜度、标签、点击原目标核验、Session／Run 绑定和输入授权不改。RUN 仍包括未知／观察失败的显示汇总，不把动画当作工作、存活、ready 或进度证据。
- 复用原 HWND、DIB 和唯一动画 timer。Anya RUN 使用 design tokens 中的 180ms；隐藏停 timer，其他状态与猫保持原时序。写作业不叠加原整图一像素呼吸位移；只绘制素材里的手／眼动作。
- 扩展 ADR-0078 的四张栅格上限：当前猫保留四张，当前 Anya 最多八张预乘 RGBA（原四姿态＋四写作业帧）。128px 为 512KiB，最大 512px 为 8MiB；这不包括 PNG 原字节、解码临时对象、合成帧、DIB 或整体 RSS。只在初载、明确换角色和 DPI 变化解码，timer 不解码，无每角色累积缓存或每 Session 新进程。
- 角色切换与 DPI 更新先构造候选缓存，成功后整体替换；切回猫清除写作业引用。不增加偏好格式、网络下载器、WebView 或日常聊天输入框。

## 验证范围

四档 DPI 的透明／预乘、循环与原图隔离、同状态观察保相位、WAIT 优先及原生绘制分别验证。预览由实际 frame 渲染器导出；合成状态的原生窗口检查不等于真实 Agent 进度、长期资源或完整视觉接受。Windows demo 的具体构建与交付另记，不因 ADR 接受便声称已部署。

Windows demo 后续已更新 clean `aa0ee27d`；原 launcher 解析与哈希验证通过，数据文件未访问。原生合成状态检查、公开发布与长期资源仍分别记账，详见实际报告。

2026-12-16：本 ADR 中已经完成的实现已随 [Alpha 9](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9) 发布，受测产品源固定 bb3fa6c1；[同源 CI 与附件记录](../testing/results/2026-12-16-alpha9-release.md)单独保存。用户 Windows 实机不可用，本版未实测；原生宿主 + 改绑仍未交付，不把侧栏误加控件撤除算成该功能完成。此前准确源的局部原生证据不追认为本版实机接受。
