# 2026-12-15—16：阿尼亚 RUN 写作业循环

依据 [ADR-0120](../../adr/0120-anya-homework-animation.md)，关联 FL-015／FL-018／FL-020、TC-ATTN-004。用户明确选择“伏案写作业”，工作台界面改版继续暂停。

## 实现与视觉

仅 Anya RUN 新增四帧写字／笔尖移动／专注眨眼／抬笔循环。FREE 仍是原坐姿眨眼，WAIT／WAIT? 仍用原提醒图与角标，猫的原 Cell／呼吸／时序保持。同状态观察保留相位，进入／离开 RUN 重置；绘制不推进相位，原 timer 的 Tick 才推进。

![实际 160×176 渲染器预览](2026-12-15-anya-homework-evidence/anya-writing.gif)

这是实际 frame 渲染器导出的 GIF／PNG，不是桌面录像。图片由内置 imagegen 以原 Anya 图作角色／画风参考生成，1254×1254 RGBA，原图保留；[文件 SHA256、来源及完整提示](../../../internal/pet/assets/ANYA_WORKING_PROVENANCE.md)。没有使用官方动画截帧。实际 160px 预览已查看；透明预乘、四档 DPI 与四个不同相位另有确定性检查。写作业不叠加原整图一像素呼吸，不能据此声称生成图中每个桌沿像素完全相同。

当前猫四张、Anya 最多八张缩放 RGBA，默认 512KiB、最大 DPI 8MiB；不把这些数字当作进程 RSS。只在初载／换角色／DPI 变化解码，timer 不解码、不累积各角色缓存。运行时没有新线程／进程或配置格式；180ms 统一由 design tokens 提供。角色切回猫清除工作帧引用，原 HWND／DIB／提醒及点击授权保持。RUN 也包含未知回退，动画不表示真实 Agent 工作／进度。

## RED → GREEN 与失败

- 初版测试误写 SessionActivity 类型名，编译失败单独保存，不记作行为 RED。修正后、旧相位始终为零时，明确 RED：tick 1 得 0 而非 1，同状态观察也不能保留第三帧。
- 初版工作帧 loader 尚未接入，四档 DPI 都明确失败“writing frames missing”。接入内置 PNG、原预乘缩放器及 RUN 专属绘制后通过。原基础缩放循环仅抽出共用函数，既有两角色资产不改。
- 相位回归覆盖模四循环、猫的原 blink、重复观察不重置、WAIT 优先、FREE／RUN 与观察过期重置；渲染覆盖四帧不同、自然循环回零、无额外呼吸位移、其他状态原样、切猫释放额外帧与最大尺寸边界。
- 初次完整 pet 包因默认沙箱拒绝 httptest 的本机回环监听而 panic；保持失败。允许既有合成监听后 pet 包 exit 0。没有改 HTTP 检查或弱化断言。
- 首次 race 在构建阶段失败，最初缺少诊断；显式 Cgo 定向输出确认链接器 `mapping output file failed: no space left on device`。保留日志，只清理本轮可重建 Windows 编译缓存与已上传产物，再串行重跑通过；不是 data race 失败，更不把最初构建失败记作通过。

## 本地实际检查

普通 `go test -p 1 -json ./...` 与 `go test -race -p 1 -json ./...` 最终均 exit 0：各 **1,391 顶层／3,197 含子项 pass，190／247 skip，27 测试 package pass，零 fail**。未变化 package 可复用 Go 缓存；Windows／外部 CLI 的条件跳过保持。vet、module verify、source limits、catalog generated 与 diff 检查通过。目录 339 项仍 designed／not_run，TC-ATTN-004 仅补设计，不按部分执行回填整体接受。

缓存构造基准显式同时构造当前角色的基础与工作帧，单次样本：猫 66.85ms、6,703,008 B/op、208 allocs/op；Anya 111.15ms、13,240,904 B/op、267 allocs/op。它是一次初始化样本，含临时 PNG 解码与分配，不是常驻大小、帧率、长期资源或稳定性能结论。

## Windows 10 原生检查

2026-12-16 00:09:14 北京时间，Windows 10 19045，独立交互式 Limited 任务执行精确 pet 测试集，**9 顶层／19 含子项通过，零 fail／skip**。测试 exe SHA256 `4c1d66749ce879c5e78b39faa794e78663609a28b6124664185e6f94a14bb6ce`；跨编译仅是交付准备，上述是 Windows 上实际执行。

实际原生 layered window 的 RUN 合成观察在 1.85 秒完成 9 次成功绘制，工作相位掩码 **1111**，四帧均到达原 DIB／UpdateLayeredWindow 路径，创建前后前台句柄相同。其他检查覆盖四档 DPI、Cat／Anya 来回换缓存而不改 surface／提醒、GDI 原对象释放、全部 Session 状态聚合及 WAIT 优先。

这是合成活动观察，没有启动真实 Agent、工作台或发送终端输入；不是现场运行状态准确性验收，也不是全屏截图、实体鼠标／IME或长期资源测量。只读回执确认任务退出 0，之后移除本次专用任务，私有测试目录下镜像剩余 0，未强制结束用户进程。桌面／剪贴板内容未采集。

## 委派与交付

尝试两份独立 CodexSaver bounded_impl（相位代码、素材／ADR 文档），均被 router 返回 needs_codex，分别命中 token／deploy，0 API calls。没有改写任务绕过检查，没有 worker 补丁；Codex 接手实现、素材、审核、检查和 Windows 操作。内置 imagegen 仅负责所示美术，素材不当作产品或实机证据。

源代码与 Windows demo 交付单独记账：此处检查不自动宣称旧安装已热更新。完整失败、最终日志、预览与清理回执见[证据索引](2026-12-15-anya-homework-evidence/index.json)。


## Windows demo 已更新

用户当前桌面阿尼亚使用的 **Agent Session Desk v2 Status Test** 已于 **2026-12-16 00:20:05 北京时间**更新到 clean `aa0ee27d0ed8787ad6d83edce3475f77876ddc32`。普通 Windows amd64／CGO=0／trimpath 构建，`vcs.modified=false`；程序 30,277,632 字节，SHA256 `0a0ac30d20e225455f3516ca3b29eeac3e0d1e8f20efa5658bf72450d3e35a25`。没有重用旧测试 exe 冒充此产品程序；原生测试的九个生产相关文件之后未改变，末次仅补缓存构造 benchmark 和文档。

新程序旁置为 `asd-anya-homework-aa0ee27d.exe`。进入原更新锁前后检查 UI 关闭、清单未变、无 pending／intent；原 `asd-reader-680b5b1f.exe` 保留，原清单非覆盖备份为 `alpha.before-anya-homework-aa0ee27d.json`，再同目录原子切换。备份 SHA256 `16eb2e94717bb44722eb003a4cd424df2c62a707648179fc9322b52bf0bc94e5`，新清单 `1c29292545c2d7de3dedf1f015aa55b8ac0a5886210ac2362a471f64de7bee02`。

原快捷方式哈希不变，Start.cmd 仍传入 Anya；独立再次调用固定 launcher 实际解析到 clean `aa0ee27d`。metadata 12／UI 7／runtime 合同不变，安装内三个 runtime 文件实读哈希匹配。scoped 后台 runtime 前后 **0→0**，不冒充非零保活验收；交付脚本对用户 data 文件读写 0、工作台启动 0，没有替换运行中的进程。

重新打开原 **Agent Session Desk v2 Status Test** 即采用新构建；RUN 写作业，FREE 坐姿眨眼，WAIT 保持原提醒。没有自动注入命令或更改真实 Session 状态，没有新 GitHub Release／标签或 main 推送。[交付回执与干净构建证据](2026-12-15-anya-homework-evidence/windows-demo/index.json)独立保存；build-info 原始尾 tab 留在 raw.gz，可读文本去尾空白。
