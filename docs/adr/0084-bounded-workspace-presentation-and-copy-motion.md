# ADR-0084：有界工作区绘制与复制移动合并

- 日期：2026-12-02
- 状态：已接受并实现；本地验证与 Windows 验收分列
- 关联：STAB-014；FR-02/03/04/11/12；FL-002/005/012/015/016/018
- 细化 ADR-0016/0027/0038/0040；不改变 Session/Run、键位、流校验或宿主设置

## 问题与参考

固定 Alpha 3 与 main 的原探针证明：无变化移动仍逐条触发整个 Model.View，密集画面加移动积压可到约 9.3 秒，无持续输出也约 4.48 秒。固定 Bubble Tea v2.1.2 的 `tea.go:910/926` 每次 Update 后构建 View，flush FPS 不能限制这个成本。见[原诊断](../testing/results/2026-12-01-tui-input-latency.md)。

参考原则及固定来源：

- [xterm.js flow control](https://xtermjs.org/docs/guides/flowcontrol/)强调解析工作量与生产速度应协调；固定[WriteBuffer.ts，7f598a36753f4d950ee63dc91bd6a92290f7e037](https://github.com/xtermjs/xterm.js/blob/7f598a36753f4d950ee63dc91bd6a92290f7e037/src/common/input/WriteBuffer.ts)为每批解析设置 12 ms 让步点。其 50 MB 安全上限不是本应用可照搬的预算，也不采用丢弃超量 PTY 字节的策略。
- [WezTerm changelog](https://wezterm.org/changelog.html)沿 #2443 固定到 [7caaf136e49c7f1785be69403c54a734a6ce6f27](https://github.com/wezterm/wezterm/commit/7caaf136e49c7f1785be69403c54a734a6ce6f27)：短暂等待以合并碎片输出，并在达到字节阈值时推进，避免只在流结束刷新。源码 `mux/src/lib.rs:129–214` 和 `config/src/config.rs:1230–1236` 的默认值／边界比提交说明的近似数字更精确。这里借鉴有限等待的取舍，未移植 Rust parser 或修改 psmux。
- 本项目[固定 Bubble Tea](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go#L910)与 renderer 源哈希沿用原诊断；Context7 的 Bubble Tea 索引仍指向旧 beta，不能作为升级或跳过固定源核查的依据。

上游只用于原则与源码对照，本轮 Go 实现独立编写，没有新依赖或第三方代码迁入。固定来源摘要、许可发现及验证在[实际报告](../testing/results/2026-12-02-tui-latency-fix.md)中保存。

## 决定

1. **只缓存一个当前工作区 View。** MouseMotion、原 pane 输入成功回执和原有 hover 回执，只有绘制前后可见状态戳一致，且与已缓存 View 的戳一致时才可复用；其他事件保守失效。戳覆盖尺寸、焦点、导航选择、代次、状态文字、分隔条与几何。模态窗口不走这个优化。复用许可只给紧随 Update 的一次 View；直接 View 仍重新计算，Cursor 独立复制。新帧、模式、主题、焦点、切换与错误不会因缓存丢失。它不缓存历史，也不根据文字相同推断 Agent 状态。
2. **限定复制端点合并。** 只允许同一个 `workspaceCopyPointer`（已绑定 generation／几何／尺寸）严格内部区域的连续、未交给 writer 的 `pointer drag` 覆盖旧端点。固定 psmux `window_ops.rs:1833–1838` 在第一／最后可见行也会自动滚动，因此边缘和越界事件不合并；首次 anchor／begin、按下、松开、键、粘贴、wheel、resize、切换和其他 FIFO 操作都是屏障。writer 先锁定封口再取坐标，一旦取走绝不改写。每个物理队列项只有一次回执；被合并的端点不新增 goroutine 或 pending 项。
3. **程序鼠标不新增轨迹丢弃。** 左／中／右及修饰拖动维持逐条 FIFO；原先 ADR-0038 的无按钮／无修饰 hover 已有 running＋latest 策略保持，不把它扩展到按住拖动或其他输入。依赖完整裸 hover 轨迹的程序仍受这一既有兼容限制，不能宣称本轮实现了原始鼠标记录无损透传。
4. **容量仍为原 64 项输入队列。** 复制手势也保留最后一个松开槽位；不可合并的边缘压力超出容量时明确拒绝额外动作，保留原 hold 以发送一次最终 release。直接返回实际拒绝原因，不能在 writer 并发排空后通过再次读取 len(channel) 猜测拒绝类型。失败不重放、不广播、不转投新 Run。
5. **完整快照消费让步。** 原来每连接至多一个 Next 命令继续存在；其已有 goroutine 在下一次 Next 前等待 `1/60 秒 + clamp(上一幅完整 View 成本, 0, 100 ms)`，等待可由连接 context 立即取消，之后仍复验 context／generation。固定 PSMux readLoop 继续逐帧扫描、解码、身份验证与错误处理，只将一份最新完整 Screen 留给 UI。这里利用的是已有“完整快照可替换”合同，**不暂停控制回复／输入 writer，不丢解析字节或增量流**，不添加后台服务或每事件 timer。

## 代价和边界

这是协作式让步，不会抢占一次已在运行的 View；复杂复制样式仍可能花几十毫秒甚至更长。等待上限约 116.7 ms，不是用户反馈时限。短间隔的 shell 回显／wheel 可能多一到两个绘制节拍；日常停顿后 pending read 的等待通常已经过去。必须同时报告改善和这些代价，不能只报最高倍数或吞吐。

保留一幅 View 会多持有当前字符串的一个引用，与 renderer 共享不可变内容；没有按 Session 累积的渲染缓存。slot 数量受原队列限制，只有一个可替换尾项；封口／取值互斥保护，不持锁做 I/O。解析／JSON、完整屏幕构建及宿主写出成本未被这个缓存消除。

Windows Terminal 最右侧 scrollbar 属于宿主，其 alt-screen／共享锁／UI 输入背压的[续查边界](../testing/results/2026-12-02-tui-host-output-latency.md)保持。慢 stdout 仍可能在固定 renderer 锁内阻塞；本轮不改宿主配置、不增加另一条输出或中断通道，不宣称现场共同卡顿已关闭。

## 验证与重新评估

按单行为 RED→GREEN：无变化移动分配、复制端点与 FIFO 屏障、取消取屏让步、边缘压力松开保留、首末可见行自动滚动；完整回归另捕获并修复缓存状态戳需对齐实际已绘制 View 的遗漏。保留失败与修复后结果。

同窗口／样式／移动突发、125 Hz 附近 paced 输入及 100 ms slow sink 使用原样八份探针，复用原固定基线；统计分阶段输入／写出反馈和资源，仍是本地合成边界。最后 endpoint、单次 down/up/key、旧代次、失败、模式／尺寸与导航排空有独立回归；完整普通／race、vet、模块和源码上限检查单列。不把它们当作 Windows、真实 Agent 或物理像素验收。

若 Next 改成增量事件流、出现新的本地高频可见状态、复制算法引入路径相关语义、需要完整 hover 轨迹，必须先扩展合同和回归，再调整合并白名单。若实机瓶颈仍在解析／复制样式、stdout 或宿主线程，另按证据推进；不放宽现有帧上限来掩盖异常。
