# ADR-0129：桌宠常驻置顶与键盘焦点分离

2026-12-17，已实现本地验证。关联 FL-020、FR-14 和 TC-ATTN-031，补充 ADR-0050／0051／0054。

桌宠显示时处于同一 Windows 交互桌面的置顶组，高于普通非置顶窗口。创建继续使用 `WS_EX_TOPMOST | WS_EX_NOACTIVATE`。首次显示、托盘恢复和菜单显示都使用 `SetWindowPos(HWND_TOPMOST)`，带 `SWP_SHOWWINDOW | SWP_NOACTIVATE | SWP_NOMOVE | SWP_NOSIZE`。拖动和 DPI 调整仍只改变位置或尺寸。

在现有窗口线程订阅 `EVENT_SYSTEM_FOREGROUND`。回调只向自己的 HWND 投递一个合并的修复消息，原窗口发现失去置顶位也走同一路径。可见时重新声明置顶，修复本身不含显示标志。隐藏期间和销毁后不执行修复，原托盘动作才显式显示。钩子随窗口在原线程撤销。没有轮询、键盘注入或向其他进程发送窗口操作。

普通窗口事件不调用工作台激活。用户明确点击宠物打开工作台或待办，继续走原宿主身份和待办重验路径。另一置顶窗口、独占全屏、其他桌面和系统安全界面的层级仍由系统决定。

[定位及验证](../testing/results/2026-12-17-resident-pet-topmost.md)。
