# 鼠标释放预留：本地原始证据

对应[实际报告](../2026-12-05-terminal-mouse-release-reservations.md)与[ADR-0097 §4.20](../../../adr/0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层)。父提交为 `3b3d165`；本轮本地提交同时保存产品候选、测试与证据，无推送／发布。

`index.json` 记录每份原始项的字节数／SHA256及压缩后摘要，`SHA256SUMS` 另核对存储项（不包含本说明和清单自身）。`.gz` 仅压缩文本，不含可执行文件、用户终端正文或真实剪贴板。构建程序只保存大小／摘要，不能直接从本目录执行。

保留缺API编译RED、scope互斥和首因优先的实际失败、逐步GREEN、最终原队列及API替身、全量Go检查、Windows交叉构建、固定源码／夹具摘要及磁盘恢复记录。`disk-full-partial-source.json` 只保存不完整准备树的结构，不将它当成功构建。旧临时产物删除范围与字节列于 `owned-build-cleanup.json`；当前使用夹具未删。

原native队列、准入计数与受控callback在本机执行；惰性Win32替身不等于Windows API。专用Main token尚未由真实release RPC消费，Go wire／receiver／UI／每binding手势表未接通。Windows离线，所有Windows产物仅交叉构建，真实默认shell长闲置、Agent及宿主渲染待验。339目录仍designed/not_run，不能由本目录升级为完整产品或Windows验收。

最终归档：442份原始项、443份存储摘要项，1,720,926 B（不含本说明／SHA清单）。全部原始解压摘要、存储摘要及无可执行payload检查通过。
