# 2026-12-13 保留原生选区的普通复制粘贴

用户明确要求复制后也保留高亮。决定见 [ADR-0102](../../adr/0102-native-selection-keeps-highlight.md)，取代上轮自动复制／拦截下一次键的策略；[上轮证据与剪贴板事故](2026-12-13-copy-input.md)保留。

## 复现与实现

- 模型 RED：连续三次 Ctrl+C（含repeat）只到达一次原生 writer，前两次被旧本地状态吞掉。删除该状态后每次都进入原 FIFO。
- Windows 修复前真实后端 RED：拖选释放后有实际合成 OSC52，CopyMode/Selection 均消失，首次 Ctrl+C 无法保持选区。使用原 runtime、真实 Manager/PowerShell/Tea Program，未读取系统剪贴板。
- v2 鼠标释放现在只退休原 gesture reservation，保留原生选区；原生有限 C-c binding 复制且不清除选区。Ctrl+V 确认退出、重新应用画面后投递一次。
- Windows 原生两组各3次通过：mouseup 不复制、连续3次 Ctrl+C 都有受控物理输出且 selection=true、Ctrl+V 恢复实时光标、显式 Enter 后原 PowerShell 副作用恰好一次。两组分别记录，不能相加为不同场景。
- 协议 peer 另验证 paste 不可在退出画面应用之前写入；复制仍在原生 copy scope。最初测试把有限 exit 回复误写为含 yank_event_id 的交互回复，严格解析拒绝；修正测试回复后复验。

## 验证与交付状态

完整检查、最终 Windows 桌面与 demo 交付结果待本轮实际执行后补记。当前 Windows demo 尚未更新，不能把新测试当作已交付版本。
