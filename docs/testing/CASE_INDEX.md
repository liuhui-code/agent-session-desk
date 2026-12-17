# 测试用例索引

> 自动生成；JSON 为编辑源。所有用例 designed / not_run，参数变体不额外计数。

[测试入口](README.md) · [设计覆盖](COVERAGE.md) · [CSV 索引](case-index.csv)

## 启动、终端、UI、焦点与 Windows

| ID | 场景 | FL | 优先级 | 阶段 | 层次 | 规范 |
| --- | --- | --- | --- | --- | --- | --- |
| [TC-LCH-001](generated/01-launch-terminal-ui.md#tc-lch-001) | 绝对路径启动通用 exe，不要求品牌注册或专用协议 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-002](generated/01-launch-terminal-ui.md#tc-lch-002) | 空格与中文路径保持完整 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-003](generated/01-launch-terminal-ui.md#tc-lch-003) | argv 数组的空参数、空格、引号与末尾反斜杠 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-004](generated/01-launch-terminal-ui.md#tc-lch-004) | 单行启动命令的解析规则与歧义错误 | FL-001、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-LCH-005](generated/01-launch-terminal-ui.md#tc-lch-005) | 直接启动模式中的 shell 元字符保持字面参数 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-006](generated/01-launch-terminal-ui.md#tc-lch-006) | 显式 shell 模式只在用户选择时解释 shell 语法 | FL-001、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-LCH-007](generated/01-launch-terminal-ui.md#tc-lch-007) | 脚本入口的启动器与参数边界 | FL-001、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-LCH-008](generated/01-launch-terminal-ui.md#tc-lch-008) | 命令别名不能被误当成全局 executable | FL-001、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-LCH-009](generated/01-launch-terminal-ui.md#tc-lch-009) | PATH 查找遵循目标环境并可核对入口 | FL-001、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-010](generated/01-launch-terminal-ui.md#tc-lch-010) | 环境变量仅作用于目标子进程 | FL-001、FL-016 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-011](generated/01-launch-terminal-ui.md#tc-lch-011) | 环境的空值、删除和大小写冲突处理 | FL-001、FL-016 | P1 | M1 | windows_e2e | 待决策 |
| [TC-LCH-012](generated/01-launch-terminal-ui.md#tc-lch-012) | 无效 executable 不产生伪运行会话 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-013](generated/01-launch-terminal-ui.md#tc-lch-013) | 工作目录不存在、为文件或无法访问 | FL-001、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-014](generated/01-launch-terminal-ui.md#tc-lch-014) | 创建前验证后 executable 或 cwd 被移除 | FL-001、FL-016 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-015](generated/01-launch-terminal-ui.md#tc-lch-015) | 启动访问被拒绝时保留明确错误 | FL-001、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-LCH-016](generated/01-launch-terminal-ui.md#tc-lch-016) | 超过支持范围的路径或命令长度 | FL-001、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-LCH-017](generated/01-launch-terminal-ui.md#tc-lch-017) | 未提交的新建表单取消不启动进程 | FL-001、FL-016 | P1 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-018](generated/01-launch-terminal-ui.md#tc-lch-018) | 启动期间重复提交不会产生隐藏重复 Run | FL-001、FL-016 | P1 | M1 | windows_e2e | 待决策 |
| [TC-LCH-019](generated/01-launch-terminal-ui.md#tc-lch-019) | 启动后立即退出的真实状态 | FL-001、FL-016 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-020](generated/01-launch-terminal-ui.md#tc-lch-020) | 慢启动与尚未就绪不等同于启动失败或 ready | FL-001、FL-016 | P1 | M1 | windows_e2e | 待决策 |
| [TC-LCH-021](generated/01-launch-terminal-ui.md#tc-lch-021) | 配置保存重载不改变参数边界 | FL-001、FL-016 | P1 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-022](generated/01-launch-terminal-ui.md#tc-lch-022) | 真实自定义 agent 最小启动闭环 | FL-001、FL-016 | P0 | M0 | manual | 待决策 |
| [TC-LCH-023](generated/01-launch-terminal-ui.md#tc-lch-023) | 执行目标与 cwd 配置保持分别处理 | FL-001、FL-016 | P1 | M1 | windows_e2e | 依据明确 |
| [TC-LCH-024](generated/01-launch-terminal-ui.md#tc-lch-024) | 空入口或只含空白的配置被拒绝 | FL-001、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-001](generated/01-launch-terminal-ui.md#tc-trm-001) | 显式辅助全屏 attach 再 detach 的基本闭环 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-002](generated/01-launch-terminal-ui.md#tc-trm-002) | 正常离开 attach 后终端模式恢复 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-003](generated/01-launch-terminal-ui.md#tc-trm-003) | attach 客户端异常退出恢复管理器 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-004](generated/01-launch-terminal-ui.md#tc-trm-004) | 目标在 attach 建立前退出 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-005](generated/01-launch-terminal-ui.md#tc-trm-005) | ASCII、中文及组合字符输入保真 | FL-002、FL-016、FL-018 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-006](generated/01-launch-terminal-ui.md#tc-trm-006) | 中文输入法候选确认与取消 | FL-002、FL-016 | P0 | M0 | manual | 依据明确 |
| [TC-TRM-007](generated/01-launch-terminal-ui.md#tc-trm-007) | 多行粘贴与显式提交边界 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-008](generated/01-launch-terminal-ui.md#tc-trm-008) | 不支持 bracketed paste 的目标降级 | FL-002、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-TRM-009](generated/01-launch-terminal-ui.md#tc-trm-009) | CRLF、LF 与尾部换行按输入合同处理 | FL-002、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-TRM-010](generated/01-launch-terminal-ui.md#tc-trm-010) | 长粘贴跨缓冲分块仍完整 | FL-002、FL-016 | P1 | M0 | windows_e2e | 待决策 |
| [TC-TRM-011](generated/01-launch-terminal-ui.md#tc-trm-011) | 颜色、光标定位与擦除序列 | FL-002、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-012](generated/01-launch-terminal-ui.md#tc-trm-012) | UTF-8 与 ANSI 序列跨读取块 | FL-002、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-013](generated/01-launch-terminal-ui.md#tc-trm-013) | alternate screen 进入退出与历史区分 | FL-002、FL-016、FL-018 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-014](generated/01-launch-terminal-ui.md#tc-trm-014) | 窗口缩放连续传递且最终尺寸正确 | FL-002、FL-016、FL-018 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-015](generated/01-launch-terminal-ui.md#tc-trm-015) | 被动预览不得改变活跃 attach 尺寸 | FL-002、FL-016 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-TRM-016](generated/01-launch-terminal-ui.md#tc-trm-016) | 单行超过终端宽度的显示与滚动 | FL-002、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-017](generated/01-launch-terminal-ui.md#tc-trm-017) | Ctrl+C 只作用于当前终端目标 | FL-002、FL-016 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-TRM-018](generated/01-launch-terminal-ui.md#tc-trm-018) | 方向键、Tab、Enter 与功能键无双重消费 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-019](generated/01-launch-terminal-ui.md#tc-trm-019) | 终端查询响应不会被当作用户命令 | FL-002、FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-020](generated/01-launch-terminal-ui.md#tc-trm-020) | 鼠标与滚轮按当前模式处理 | FL-002、FL-016、FL-018 | P1 | M0 | manual | 待决策 |
| [TC-TRM-021](generated/01-launch-terminal-ui.md#tc-trm-021) | 异常字节与未结束控制序列不会破坏管理器 | FL-002、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-TRM-022](generated/01-launch-terminal-ui.md#tc-trm-022) | 被动预览中的控制序列不会越权改变宿主 | FL-002、FL-016 | P1 | M3 | windows_e2e | 待决策 |
| [TC-UI-001](generated/01-launch-terminal-ui.md#tc-ui-001) | 英文石墨灰逻辑 Tab 工作区、侧栏和快捷栏 | FL-003 | P1 | M0 | manual | 依据明确 |
| [TC-UI-002](generated/01-launch-terminal-ui.md#tc-ui-002) | 空列表的引导与 Enter 边界 | FL-003 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-UI-003](generated/01-launch-terminal-ui.md#tc-ui-003) | 长名称与 CJK 列宽不遮挡关键状态 | FL-003 | P1 | M2 | windows_e2e | 依据明确 |
| [TC-UI-004](generated/01-launch-terminal-ui.md#tc-ui-004) | 窄窗口与最小布局退化 | FL-003 | P1 | M0 | windows_e2e | 待决策 |
| [TC-UI-005](generated/01-launch-terminal-ui.md#tc-ui-005) | 对话框验证错误保留用户上下文 | FL-003 | P1 | M1 | windows_e2e | 依据明确 |
| [TC-UI-006](generated/01-launch-terminal-ui.md#tc-ui-006) | 状态含义不只依赖颜色 | FL-003 | P1 | M2 | manual | 依据明确 |
| [TC-UI-007](generated/01-launch-terminal-ui.md#tc-ui-007) | 预览只更新当前选择的会话 | FL-003 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-UI-008](generated/01-launch-terminal-ui.md#tc-ui-008) | 预览读取失败时管理操作仍可用 | FL-003 | P1 | M2 | windows_e2e | 依据明确 |
| [TC-UI-009](generated/01-launch-terminal-ui.md#tc-ui-009) | Charm v2 键盘事件适配无重复动作 | FL-003 | P0 | M0 | contract | 依据明确 |
| [TC-UI-010](generated/01-launch-terminal-ui.md#tc-ui-010) | Charm v2 View 与布局尺寸回归 | FL-003 | P1 | M0 | contract | 依据明确 |
| [TC-UI-011](generated/01-launch-terminal-ui.md#tc-ui-011) | Charm v2 配套组件的粘贴与颜色回归 | FL-003 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-UI-012](generated/01-launch-terminal-ui.md#tc-ui-012) | 真实运行视觉验收及来源可追溯 | FL-003 | P1 | M0 | manual | 依据明确 |
| [TC-FOC-001](generated/01-launch-terminal-ui.md#tc-foc-001) | 管理器表单输入不泄漏给 agent | FL-012 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-FOC-002](generated/01-launch-terminal-ui.md#tc-foc-002) | attach 输入不同时触发管理命令 | FL-012 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-FOC-003](generated/01-launch-terminal-ui.md#tc-foc-003) | 跨会话草稿各自保留且目标不串用 | FL-012 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-FOC-004](generated/01-launch-terminal-ui.md#tc-foc-004) | 管理器草稿不覆盖子终端未提交输入 | FL-012 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-FOC-005](generated/01-launch-terminal-ui.md#tc-foc-005) | 焦点切换边界上的单个按键不重复或错投 | FL-012 | P0 | M1 | windows_e2e | 待决策 |
| [TC-FOC-006](generated/01-launch-terminal-ui.md#tc-foc-006) | 弹窗确认与取消只完成一次动作 | FL-012 | P1 | M1 | windows_e2e | 待决策 |
| [TC-FOC-007](generated/01-launch-terminal-ui.md#tc-foc-007) | 失去外部窗口焦点后无幽灵重复输入 | FL-012 | P0 | M1 | manual | 依据明确 |
| [TC-FOC-008](generated/01-launch-terminal-ui.md#tc-foc-008) | 输入法切换不触发全局会话动作 | FL-012 | P0 | M0 | manual | 依据明确 |
| [TC-FOC-009](generated/01-launch-terminal-ui.md#tc-foc-009) | 快捷键帮助与实际配置一致 | FL-012 | P1 | M1 | manual | 待决策 |
| [TC-FOC-010](generated/01-launch-terminal-ui.md#tc-foc-010) | 草稿正在编辑时目标 Run 改变 | FL-012、FL-013 | P0 | M3 | windows_e2e | 待决策 |
| [TC-FOC-011](generated/01-launch-terminal-ui.md#tc-foc-011) | resize 期间表单光标与输入焦点保持一致 | FL-012 | P1 | M1 | windows_e2e | 依据明确 |
| [TC-FOC-012](generated/01-launch-terminal-ui.md#tc-foc-012) | 多行编辑键不意外当作发送确认 | FL-012 | P0 | M3 | windows_e2e | 待决策 |
| [TC-WIN-001](generated/01-launch-terminal-ui.md#tc-win-001) | 未安装 WSL 的原生 Windows 最小路径 | FL-016 | P0 | M0 | manual | 依据明确 |
| [TC-WIN-002](generated/01-launch-terminal-ui.md#tc-win-002) | Windows 构建、CPU 架构与终端版本支持矩阵 | FL-016 | P1 | M4 | release | 待决策 |
| [TC-WIN-003](generated/01-launch-terminal-ui.md#tc-win-003) | 终端字体、缩放与语言环境组合 | FL-016 | P1 | M0 | manual | 待决策 |
| [TC-WIN-004](generated/01-launch-terminal-ui.md#tc-win-004) | psmux 缺失、版本不匹配与不可执行 | FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-WIN-005](generated/01-launch-terminal-ui.md#tc-win-005) | 正式 psmux 与同版本字符串开发构建可区分 | FL-016 | P1 | M0 | contract | 依据明确 |
| [TC-WIN-006](generated/01-launch-terminal-ui.md#tc-win-006) | 产品私有后台配置不污染用户环境 | FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-WIN-007](generated/01-launch-terminal-ui.md#tc-win-007) | Windows 用户名与产品数据目录含空格/中文 | FL-016 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-WIN-008](generated/01-launch-terminal-ui.md#tc-win-008) | 锁屏、休眠唤醒与时间变化后的终端恢复 | FL-016 | P1 | M2 | manual | 依据明确 |

## 会话、后台、恢复与存储

| ID | 场景 | FL | 优先级 | 阶段 | 层次 | 规范 |
| --- | --- | --- | --- | --- | --- | --- |
| [TC-SESSION-001](generated/02-sessions-recovery-storage.md#tc-session-001) | 空会话集合中的浏览与退出不创建运行 | FL-004、FL-005 | P1 | M2 | integration | 依据明确 |
| [TC-SESSION-002](generated/02-sessions-recovery-storage.md#tc-session-002) | 相同启动模板创建不同会话身份 | FL-004、FL-005 | P0 | M2 | integration | 依据明确 |
| [TC-SESSION-003](generated/02-sessions-recovery-storage.md#tc-session-003) | 重命名不改变身份与运行 | FL-004、FL-005 | P1 | M2 | integration | 依据明确 |
| [TC-SESSION-004](generated/02-sessions-recovery-storage.md#tc-session-004) | 重复名称按已决规则处理而不覆盖会话 | FL-004、FL-005 | P1 | M2 | integration | 待决策 |
| [TC-SESSION-005](generated/02-sessions-recovery-storage.md#tc-session-005) | 名称边界与特殊字符不会进入后台命令 | FL-004、FL-005 | P1 | M2 | integration | 待决策 |
| [TC-SESSION-006](generated/02-sessions-recovery-storage.md#tc-session-006) | 搜索规则与结果寻址分离 | FL-004、FL-005 | P1 | M2 | integration | 依据明确 |
| [TC-SESSION-007](generated/02-sessions-recovery-storage.md#tc-session-007) | 排序过滤变化不把选中目标换成同行号会话 | FL-004、FL-005 | P0 | M2 | integration | 依据明确 |
| [TC-SESSION-008](generated/02-sessions-recovery-storage.md#tc-session-008) | 移动分组不改变运行与历史归属 | FL-004、FL-005 | P1 | M2 | integration | 依据明确 |
| [TC-SESSION-009](generated/02-sessions-recovery-storage.md#tc-session-009) | 关闭视图再打开仍指向原会话 | FL-004、FL-005、FL-006 | P0 | M2 | integration | 依据明确 |
| [TC-SESSION-010](generated/02-sessions-recovery-storage.md#tc-session-010) | 连续切换仅允许按需创建 attach 客户端 | FL-004、FL-005、FL-006 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-SESSION-011](generated/02-sessions-recovery-storage.md#tc-session-011) | 已退出会话归档保留可识别的历史 | FL-004、FL-011 | P1 | M2 | integration | 依据明确 |
| [TC-SESSION-012](generated/02-sessions-recovery-storage.md#tc-session-012) | 运行中会话归档遵守明确处置策略 | FL-004、FL-006、FL-011 | P1 | M2 | integration | 待决策 |
| [TC-SESSION-013](generated/02-sessions-recovery-storage.md#tc-session-013) | 删除范围明确且不波及其他记录 | FL-004、FL-011、FL-013 | P2 | M2 | integration | 依据明确 |
| [TC-SESSION-014](generated/02-sessions-recovery-storage.md#tc-session-014) | 并发重命名与过期列表操作不误作用于替代会话 | FL-004、FL-005、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-LIFE-001](generated/02-sessions-recovery-storage.md#tc-life-001) | detach 后原任务继续运行 | FL-006、FL-005 | P0 | M0 | windows_e2e | 依据明确 |
| [TC-LIFE-002](generated/02-sessions-recovery-storage.md#tc-life-002) | 正常退出管理器保留终端后台 | FL-006 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-LIFE-003](generated/02-sessions-recovery-storage.md#tc-life-003) | TUI 被强制结束不连带终止托管任务 | FL-006、FL-013 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-LIFE-004](generated/02-sessions-recovery-storage.md#tc-life-004) | attach 客户端异常退出不等于 agent 退出 | FL-006、FL-013 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-LIFE-005](generated/02-sessions-recovery-storage.md#tc-life-005) | agent 正常退出后终端不再被视为活跃 agent | FL-005、FL-011、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-LIFE-006](generated/02-sessions-recovery-storage.md#tc-life-006) | 非零退出保留失败原因与既有输出 | FL-011、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-LIFE-007](generated/02-sessions-recovery-storage.md#tc-life-007) | agent 退出而 shell 留存时区分两层存活 | FL-005、FL-006、FL-013 | P0 | M1 | windows_e2e | 依据明确 |
| [TC-LIFE-008](generated/02-sessions-recovery-storage.md#tc-life-008) | 后端 session 存在但缺少 agent 证据时保持未知 | FL-005、FL-013 | P0 | M2 | contract | 依据明确 |
| [TC-LIFE-009](generated/02-sessions-recovery-storage.md#tc-life-009) | 明确重启生成新 Run 并保留历史边界 | FL-005、FL-011 | P0 | M2 | integration | 依据明确 |
| [TC-LIFE-010](generated/02-sessions-recovery-storage.md#tc-life-010) | PID 复用不能让旧 Run 关联或停止新进程 | FL-005、FL-006、FL-013 | P0 | M2 | contract | 依据明确 |
| [TC-LIFE-011](generated/02-sessions-recovery-storage.md#tc-life-011) | 后端 pane 标识复用不继承旧 Run | FL-005、FL-006、FL-013 | P0 | M2 | contract | 依据明确 |
| [TC-LIFE-012](generated/02-sessions-recovery-storage.md#tc-life-012) | 同 cwd 同命令的会话重连保持各自身份 | FL-005、FL-006 | P0 | M2 | integration | 依据明确 |
| [TC-LIFE-013](generated/02-sessions-recovery-storage.md#tc-life-013) | 正常停止只结束明确选中的 Run | FL-004、FL-006、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-LIFE-014](generated/02-sessions-recovery-storage.md#tc-life-014) | 拒绝退出与子进程的停止升级策略 | FL-006、FL-013 | P0 | M2 | integration | 待决策 |
| [TC-LIFE-015](generated/02-sessions-recovery-storage.md#tc-life-015) | 停止旧 Run 与新 Run 启动竞态不误杀新运行 | FL-005、FL-013 | P0 | M2 | contract | 依据明确 |
| [TC-LIFE-016](generated/02-sessions-recovery-storage.md#tc-life-016) | 重复停止不会操作另一 Run | FL-005、FL-013 | P1 | M2 | integration | 依据明确 |
| [TC-LIFE-017](generated/02-sessions-recovery-storage.md#tc-life-017) | 并发重启按已决规则保持单一当前 Run | FL-005、FL-013 | P0 | M2 | integration | 待决策 |
| [TC-LIFE-018](generated/02-sessions-recovery-storage.md#tc-life-018) | 单会话后端 server 故障不错误清理其他会话 | FL-006、FL-013 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-STORE-001](generated/02-sessions-recovery-storage.md#tc-store-001) | 首次初始化不产生虚假历史或覆盖其他目录 | FL-011、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-STORE-002](generated/02-sessions-recovery-storage.md#tc-store-002) | 元数据 Unicode 与特殊字符持久化往返 | FL-005、FL-011 | P1 | M1 | integration | 依据明确 |
| [TC-STORE-003](generated/02-sessions-recovery-storage.md#tc-store-003) | 语法损坏的 TOML 不静默替换为可执行配置 | FL-001、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-STORE-004](generated/02-sessions-recovery-storage.md#tc-store-004) | 缺失或空配置按明确初始化策略处理 | FL-001、FL-013 | P1 | M1 | integration | 待决策 |
| [TC-STORE-005](generated/02-sessions-recovery-storage.md#tc-store-005) | 未知配置键和更高 schema 版本有可预测结果 | FL-001、FL-013 | P1 | M1 | integration | 待决策 |
| [TC-STORE-006](generated/02-sessions-recovery-storage.md#tc-store-006) | 配置保存中断不留下无提示的半份有效配置 | FL-001、FL-013 | P0 | M1 | integration | 待决策 |
| [TC-STORE-007](generated/02-sessions-recovery-storage.md#tc-store-007) | 配置只读或文件被占用时不显示保存成功 | FL-001、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-STORE-008](generated/02-sessions-recovery-storage.md#tc-store-008) | 数据库只读时元数据变更不能伪装提交 | FL-004、FL-013 | P0 | M1 | integration | 依据明确 |
| [TC-STORE-009](generated/02-sessions-recovery-storage.md#tc-store-009) | 数据库容量不足时保留已提交记录 | FL-005、FL-011、FL-013 | P0 | M1 | integration | 依据明确 |
| [TC-STORE-010](generated/02-sessions-recovery-storage.md#tc-store-010) | 数据库 busy 与锁等待按已定有界策略处理 | FL-004、FL-013 | P1 | M2 | integration | 待决策 |
| [TC-STORE-011](generated/02-sessions-recovery-storage.md#tc-store-011) | 多个入口并发写不同会话不丢失已提交更新 | FL-004、FL-005、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-STORE-012](generated/02-sessions-recovery-storage.md#tc-store-012) | 损坏数据库不被静默重建成空成功状态 | FL-011、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-STORE-013](generated/02-sessions-recovery-storage.md#tc-store-013) | 旧产品读取未来数据库版本不会破坏数据 | FL-011、FL-013 | P0 | M4 | integration | 待决策 |
| [TC-STORE-014](generated/02-sessions-recovery-storage.md#tc-store-014) | 数据库正常迁移保持身份和引用关系 | FL-005、FL-011、FL-013 | P0 | M4 | integration | 待决策 |
| [TC-STORE-015](generated/02-sessions-recovery-storage.md#tc-store-015) | 数据库迁移中断按已定恢复合同处理 | FL-005、FL-011、FL-013 | P0 | M4 | integration | 待决策 |
| [TC-STORE-016](generated/02-sessions-recovery-storage.md#tc-store-016) | 产品回退时兼容限制明确且不逆向破坏数据 | FL-011、FL-013 | P1 | M4 | integration | 待决策 |
| [TC-STORE-017](generated/02-sessions-recovery-storage.md#tc-store-017) | 日志轮转边界按字节预算正确保留范围 | FL-007、FL-011、FL-015 | P1 | M2 | integration | 待决策 |
| [TC-STORE-018](generated/02-sessions-recovery-storage.md#tc-store-018) | 读取与轮转并发不拼接不同 Run 的文件 | FL-005、FL-007、FL-011 | P0 | M2 | integration | 待决策 |
| [TC-STORE-019](generated/02-sessions-recovery-storage.md#tc-store-019) | 日志磁盘满或不可写时明确记录缺口 | FL-007、FL-011、FL-013 | P1 | M2 | integration | 待决策 |
| [TC-STORE-020](generated/02-sessions-recovery-storage.md#tc-store-020) | 无自有消费者期间只承诺后端保留的历史 | FL-006、FL-007、FL-011 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-STORE-021](generated/02-sessions-recovery-storage.md#tc-store-021) | 清理日志不跟随外部路径删除无关数据 | FL-007、FL-011、FL-013 | P0 | M2 | integration | 待决策 |
| [TC-STORE-022](generated/02-sessions-recovery-storage.md#tc-store-022) | 配置变更只按已定时机影响后续运行 | FL-001、FL-005、FL-013 | P1 | M2 | integration | 待决策 |
| [TC-REC-001](generated/02-sessions-recovery-storage.md#tc-rec-001) | 创建开始记录后后端创建失败可以辨认 | FL-005、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-REC-002](generated/02-sessions-recovery-storage.md#tc-rec-002) | 后端已创建但元数据提交前崩溃的恢复 | FL-005、FL-006、FL-013 | P0 | M1 | integration | 待决策 |
| [TC-REC-003](generated/02-sessions-recovery-storage.md#tc-rec-003) | 创建意图已落盘但进程未启动时崩溃的恢复 | FL-005、FL-013 | P1 | M1 | integration | 待决策 |
| [TC-REC-004](generated/02-sessions-recovery-storage.md#tc-rec-004) | 外部 psmux 会话与名称碰撞不会被误领养或清理 | FL-005、FL-006、FL-013 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-REC-005](generated/02-sessions-recovery-storage.md#tc-rec-005) | 停止命令返回丢失时依据实际状态恢复 | FL-006、FL-013 | P0 | M2 | contract | 依据明确 |
| [TC-REC-006](generated/02-sessions-recovery-storage.md#tc-rec-006) | 界面关闭期间 agent 退出后重开不自动续跑 | FL-006、FL-011、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-REC-007](generated/02-sessions-recovery-storage.md#tc-rec-007) | 重启测试机器后历史记录不伪装成可接回活进程 | FL-006、FL-011、FL-013 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-REC-008](generated/02-sessions-recovery-storage.md#tc-rec-008) | 持久化期间虚拟机断电后的恢复边界 | FL-005、FL-011、FL-013 | P2 | M4 | windows_e2e | 待决策 |
| [TC-REC-009](generated/02-sessions-recovery-storage.md#tc-rec-009) | 睡眠唤醒后的会话状态根据证据重新核对 | FL-006、FL-013 | P1 | M2 | windows_e2e | 依据明确 |
| [TC-REC-010](generated/02-sessions-recovery-storage.md#tc-rec-010) | 历史 cwd 不可用时明确重启失败而不切换到其他目录 | FL-001、FL-005、FL-011、FL-013 | P1 | M1 | integration | 依据明确 |
| [TC-REC-011](generated/02-sessions-recovery-storage.md#tc-rec-011) | 系统墙钟跳变不改变 Run 身份或事件因果 | FL-005、FL-011、FL-013 | P1 | M2 | contract | 依据明确 |
| [TC-REC-012](generated/02-sessions-recovery-storage.md#tc-rec-012) | 不支持或失败的原生 resume 不伪装成历史恢复成功 | FL-011、FL-013 | P1 | M2 | integration | 依据明确 |

## 输出、投递、队列、控制 CLI 与回复

| ID | 场景 | FL | 优先级 | 阶段 | 层次 | 规范 |
| --- | --- | --- | --- | --- | --- | --- |
| [TC-READ-001](generated/03-output-messaging.md#tc-read-001) | 读取指定输出同时保留完整来源且不写入终端 | FL-007 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-READ-002](generated/03-output-messaging.md#tc-read-002) | 相似名称与重命名后仍按稳定身份读取 | FL-007、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-READ-003](generated/03-output-messaging.md#tc-read-003) | 其他会话的游标不得串读 | FL-007、FL-005 | P0 | M3 | contract | 依据明确 |
| [TC-READ-004](generated/03-output-messaging.md#tc-read-004) | 旧 Run 游标不能无提示跨入新 Run | FL-007、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-READ-005](generated/03-output-messaging.md#tc-read-005) | 无输出与范围末尾的空结果可以区分故障 | FL-007 | P1 | M3 | integration | 依据明确 |
| [TC-READ-006](generated/03-output-messaging.md#tc-read-006) | 固定历史按页读取无无声遗漏或重复 | FL-007 | P1 | M3 | contract | 依据明确 |
| [TC-READ-007](generated/03-output-messaging.md#tc-read-007) | 读取时新增输出的分页语义明确 | FL-007 | P1 | M3 | integration | 待决策 |
| [TC-READ-008](generated/03-output-messaging.md#tc-read-008) | 历史轮转后旧游标返回可见缺口 | FL-007、FL-013 | P1 | M3 | integration | 依据明确 |
| [TC-READ-009](generated/03-output-messaging.md#tc-read-009) | TUI 和消费者关闭期间的未采集区间不伪造完整日志 | FL-007、FL-006 | P1 | M3 | integration | 依据明确 |
| [TC-READ-010](generated/03-output-messaging.md#tc-read-010) | 引用快照在源内容追加或清理后保持提交时正文 | FL-007、FL-008 | P0 | M3 | integration | 依据明确 |
| [TC-READ-011](generated/03-output-messaging.md#tc-read-011) | 原始 VT、屏幕快照与结构化历史不混称 | FL-007 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-READ-012](generated/03-output-messaging.md#tc-read-012) | 单条超长输出按字节预算限制而非仅按行数 | FL-007、FL-015 | P1 | M3 | integration | 待决策 |
| [TC-READ-013](generated/03-output-messaging.md#tc-read-013) | 分块边界上的 UTF-8 与组合字符不损坏正文 | FL-007 | P1 | M3 | contract | 依据明确 |
| [TC-READ-014](generated/03-output-messaging.md#tc-read-014) | 畸形与越界游标不触发任意文件访问 | FL-007、FL-013 | P0 | M3 | contract | 依据明确 |
| [TC-READ-015](generated/03-output-messaging.md#tc-read-015) | 读取过程中来源退出仍保留真实 Run 与边界 | FL-007、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-001](generated/03-output-messaging.md#tc-send-001) | 未知 CLI 显式投递只升级到可证明状态 | FL-008、FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-002](generated/03-output-messaging.md#tc-send-002) | 仅粘贴不额外发送提交键 | FL-008 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-SEND-003](generated/03-output-messaging.md#tc-send-003) | 粘贴并提交使用目标已声明的提交方式 | FL-008 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-SEND-004](generated/03-output-messaging.md#tc-send-004) | 中文多行与尾随换行的传输符合明确文本合同 | FL-008 | P1 | M3 | windows_e2e | 待决策 |
| [TC-SEND-005](generated/03-output-messaging.md#tc-send-005) | Shell 元字符作为正文传输而不在管理器侧执行 | FL-008、FL-013 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-SEND-006](generated/03-output-messaging.md#tc-send-006) | 并发临时文件和命名缓冲区不交叉污染 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-007](generated/03-output-messaging.md#tc-send-007) | 提交请求后切换 UI 不改变已绑定目标 | FL-008、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-008](generated/03-output-messaging.md#tc-send-008) | 空白正文与终端控制字节使用明确验证规则 | FL-008 | P1 | M3 | integration | 待决策 |
| [TC-SEND-009](generated/03-output-messaging.md#tc-send-009) | 消息正文上限按编码字节验收 | FL-008、FL-015 | P1 | M3 | integration | 待决策 |
| [TC-SEND-010](generated/03-output-messaging.md#tc-send-010) | 相同幂等键与相同载荷重试只建立一个请求 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-011](generated/03-output-messaging.md#tc-send-011) | 相同幂等键但目标或载荷不同不得静默复用成功 | FL-008、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-SEND-012](generated/03-output-messaging.md#tc-send-012) | 多个进程同时重试相同幂等请求仍只建立一项 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-013](generated/03-output-messaging.md#tc-send-013) | 入队持久化失败时不先写入目标 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-014](generated/03-output-messaging.md#tc-send-014) | 入队已提交但返回给发送者前断开仍可幂等找回 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-015](generated/03-output-messaging.md#tc-send-015) | 部分写入后通道失败不标为完整输入写入 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-016](generated/03-output-messaging.md#tc-send-016) | Host 写出后回执落盘前崩溃恢复为不确定而非自动重放 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-017](generated/03-output-messaging.md#tc-send-017) | 后端命令返回成功不等于 agent 接收与完成 | FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-SEND-018](generated/03-output-messaging.md#tc-send-018) | 消息入队后原指令文件变化不替换已保存正文 | FL-008 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-001](generated/03-output-messaging.md#tc-queue-001) | 无消费者时消息落盘但不会自动推进 | FL-009、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-002](generated/03-output-messaging.md#tc-queue-002) | busy 到 ready 后由共享 Host 在 UI 关闭时投递 | FL-009 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-QUEUE-003](generated/03-output-messaging.md#tc-queue-003) | 输出静默不能把未知 CLI 变成 ready | FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-004](generated/03-output-messaging.md#tc-queue-004) | approval 状态不被普通消息注入当作 ready | FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-005](generated/03-output-messaging.md#tc-queue-005) | 旧 Run 的 ready 信号不能释放新 Run 的消息 | FL-009、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-006](generated/03-output-messaging.md#tc-queue-006) | 已知较旧的 ready 事件不能覆盖更新的 busy | FL-009 | P0 | M3 | contract | 依据明确 |
| [TC-QUEUE-007](generated/03-output-messaging.md#tc-queue-007) | attach 用户占用输入时默认暂缓自动投递 | FL-009、FL-012 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-QUEUE-008](generated/03-output-messaging.md#tc-queue-008) | 无法确认外部 attach 占用时保持等待 | FL-009、FL-012 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-009](generated/03-output-messaging.md#tc-queue-009) | 投递检查与用户取得输入之间的竞争不能交错正文 | FL-009、FL-012、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-010](generated/03-output-messaging.md#tc-queue-010) | 无活跃 Run 时入队保持等待直到显式指定 | FL-009、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-011](generated/03-output-messaging.md#tc-queue-011) | 目标重启后旧队列暂停且原因可见 | FL-009、FL-005、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-012](generated/03-output-messaging.md#tc-queue-012) | 后端 pane 或 PID 复用不能绕过逻辑 Run 校验 | FL-009、FL-005、FL-013 | P0 | M3 | contract | 依据明确 |
| [TC-QUEUE-013](generated/03-output-messaging.md#tc-queue-013) | 多发送者正文与提交按同一投递顺序串行完成 | FL-009、FL-008、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-014](generated/03-output-messaging.md#tc-queue-014) | 一个目标 busy 不应无故阻塞其他可投递目标 | FL-009 | P1 | M3 | integration | 依据明确 |
| [TC-QUEUE-015](generated/03-output-messaging.md#tc-queue-015) | 重复 ready 通知不重复消费同一消息 | FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-016](generated/03-output-messaging.md#tc-queue-016) | 同时启动两个 Host 不产生两个有效消费者 | FL-009、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-017](generated/03-output-messaging.md#tc-queue-017) | 旧 Host 暂停后恢复不能与新所有者同时写入 | FL-009、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-QUEUE-018](generated/03-output-messaging.md#tc-queue-018) | Host 在领取后首次写入前崩溃时根据证据恢复 | FL-009、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-019](generated/03-output-messaging.md#tc-queue-019) | 已持久化 input_written 的请求在 Host 重启后不重放 | FL-009、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-020](generated/03-output-messaging.md#tc-queue-020) | 取消与领取或写入竞争具有明确边界 | FL-009、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-QUEUE-021](generated/03-output-messaging.md#tc-queue-021) | 就绪信号源断开后不沿用过时 ready | FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-022](generated/03-output-messaging.md#tc-queue-022) | 队列容量上下界与拒绝行为可核对 | FL-009、FL-015、FL-013 | P1 | M3 | integration | 待决策 |
| [TC-QUEUE-023](generated/03-output-messaging.md#tc-queue-023) | 消息有效期与系统时钟变化按已定策略处理 | FL-009 | P1 | M3 | integration | 待决策 |
| [TC-QUEUE-024](generated/03-output-messaging.md#tc-queue-024) | 快速 ready/busy 事件不会被绘制合并误当作持续可写 | FL-009 | P0 | M3 | integration | 依据明确 |
| [TC-QUEUE-025](generated/03-output-messaging.md#tc-queue-025) | Host 正常关闭时保留已接受队列与未完成尝试 | FL-009、FL-013、FL-006 | P0 | M3 | integration | 依据明确 |
| [TC-CTL-001](generated/03-output-messaging.md#tc-ctl-001) | 具备工具能力的 agent 实际调用 list/read/send/status | FL-010、FL-007、FL-008 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-CTL-002](generated/03-output-messaging.md#tc-ctl-002) | 列表返回稳定身份及可证明状态 | FL-010、FL-005 | P1 | M3 | integration | 依据明确 |
| [TC-CTL-003](generated/03-output-messaging.md#tc-ctl-003) | 消息状态查询不把等待时长当作完成 | FL-010、FL-008 | P0 | M3 | integration | 依据明确 |
| [TC-CTL-004](generated/03-output-messaging.md#tc-ctl-004) | 无效参数与命令错误具有稳定机器可读合同 | FL-010、FL-013 | P1 | M3 | integration | 待决策 |
| [TC-CTL-005](generated/03-output-messaging.md#tc-ctl-005) | 不存在的 Session/Run/消息 ID 不回落到当前会话 | FL-010、FL-005、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-CTL-006](generated/03-output-messaging.md#tc-ctl-006) | 只读命令不改变 agent 输入或启动新 Run | FL-010、FL-007、FL-011 | P1 | M3 | integration | 依据明确 |
| [TC-CTL-007](generated/03-output-messaging.md#tc-ctl-007) | IPC 或存储不可达时错误不伪装为业务成功 | FL-010、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-CTL-008](generated/03-output-messaging.md#tc-ctl-008) | 结构化输出中中文及换行不会破坏记录边界 | FL-010 | P1 | M3 | integration | 待决策 |
| [TC-CTL-009](generated/03-output-messaging.md#tc-ctl-009) | 指令文件路径含空格中文及文件不可读时行为明确 | FL-010、FL-008 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-CTL-010](generated/03-output-messaging.md#tc-ctl-010) | CLI 超时重试可以找回同一请求而非重复建立 | FL-010、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-CTL-011](generated/03-output-messaging.md#tc-ctl-011) | 普通终端文字不被管理器当成 agent 工具调用 | FL-010 | P1 | M3 | integration | 依据明确 |
| [TC-REPLY-001](generated/03-output-messaging.md#tc-reply-001) | A 请求 B 后按 message_id 得到真实关联回复 | FL-014、FL-010 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-REPLY-002](generated/03-output-messaging.md#tc-reply-002) | 回复到达、完成声明和用户验收分别表达 | FL-014、FL-008 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-003](generated/03-output-messaging.md#tc-reply-003) | 错误 Run 的回复不能完成当前请求 | FL-014、FL-005、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-004](generated/03-output-messaging.md#tc-reply-004) | 不存在的 reply_to 不误挂到最近请求 | FL-014、FL-013 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-005](generated/03-output-messaging.md#tc-reply-005) | 延迟旧 Run 回复不影响同 Session 的新运行 | FL-014、FL-005 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-006](generated/03-output-messaging.md#tc-reply-006) | 重复回复的去重语义由稳定回复标识决定 | FL-014、FL-013 | P1 | M3 | integration | 待决策 |
| [TC-REPLY-007](generated/03-output-messaging.md#tc-reply-007) | 多条进度与最终回复的聚合规则明确 | FL-014 | P1 | M3 | integration | 待决策 |
| [TC-REPLY-008](generated/03-output-messaging.md#tc-reply-008) | 终端出现 done 或完成样式文本不能伪造关联回执 | FL-014、FL-008 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-009](generated/03-output-messaging.md#tc-reply-009) | 并发请求乱序返回仍逐项正确关联 | FL-014、FL-010 | P0 | M3 | integration | 依据明确 |
| [TC-REPLY-010](generated/03-output-messaging.md#tc-reply-010) | 相同消息编号的错误来源会话不能冒充回复方 | FL-014、FL-005、FL-013 | P0 | M3 | integration | 待决策 |

## 资源、长稳、控制边界、发布与属性测试

| ID | 场景 | FL | 优先级 | 阶段 | 层次 | 规范 |
| --- | --- | --- | --- | --- | --- | --- |
| [TC-PERF-001](generated/04-resilience-resources-release.md#tc-perf-001) | 0/1/5/10 会话全进程树基线 | FL-015、FL-016 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-PERF-002](generated/04-resilience-resources-release.md#tc-perf-002) | 禁预热仅作用于产品后台 | FL-015、FL-006 | P1 | M0 | windows_e2e | 依据明确 |
| [TC-PERF-003](generated/04-resilience-resources-release.md#tc-perf-003) | 仅刷新可见预览而非后台全部屏幕 | FL-015、FL-003 | P1 | M2 | windows_e2e | 依据明确 |
| [TC-PERF-004](generated/04-resilience-resources-release.md#tc-perf-004) | 单会话持续输出达到缓存上限 | FL-015、FL-007 | P1 | M1 | windows_e2e | 待决策 |
| [TC-PERF-005](generated/04-resilience-resources-release.md#tc-perf-005) | 十会话同时高频输出仍可操作 | FL-015、FL-004 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-006](generated/04-resilience-resources-release.md#tc-perf-006) | 超长无换行输出不能绕过字节预算 | FL-015、FL-007 | P1 | M1 | windows_e2e | 待决策 |
| [TC-PERF-007](generated/04-resilience-resources-release.md#tc-perf-007) | 消息和待处理事件上限施加背压 | FL-015、FL-009、FL-013 | P0 | M3 | windows_e2e | 待决策 |
| [TC-PERF-008](generated/04-resilience-resources-release.md#tc-perf-008) | 日志轮转的磁盘与句柄上限 | FL-015、FL-007 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-009](generated/04-resilience-resources-release.md#tc-perf-009) | 反复 attach/detach 后客户端资源回落 | FL-015、FL-002、FL-006 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-010](generated/04-resilience-resources-release.md#tc-perf-010) | 会话反复创建停止不留下孤儿 | FL-015、FL-004、FL-013 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-011](generated/04-resilience-resources-release.md#tc-perf-011) | 大历史列表与输出分页保持有界 | FL-015、FL-004、FL-007 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-012](generated/04-resilience-resources-release.md#tc-perf-012) | 空闲后的 CPU 与定时器开销 | FL-015 | P1 | M0 | windows_e2e | 待决策 |
| [TC-PERF-013](generated/04-resilience-resources-release.md#tc-perf-013) | 窗口尺寸和屏幕缓存上限 | FL-015、FL-002 | P1 | M1 | windows_e2e | 待决策 |
| [TC-PERF-014](generated/04-resilience-resources-release.md#tc-perf-014) | 退出 UI 释放自身缓存且后台仍活着 | FL-015、FL-006 | P1 | M2 | windows_e2e | 依据明确 |
| [TC-PERF-015](generated/04-resilience-resources-release.md#tc-perf-015) | 慢 capture 与坏会话不阻塞所有管理操作 | FL-015、FL-013、FL-004 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PERF-016](generated/04-resilience-resources-release.md#tc-perf-016) | 机器内存压力下错误与恢复可观察 | FL-015、FL-013 | P1 | M4 | windows_e2e | 待决策 |
| [TC-SOAK-001](generated/04-resilience-resources-release.md#tc-soak-001) | 8 小时混合会话稳定性 | FL-015、FL-006、FL-013 | P1 | M4 | soak | 待决策 |
| [TC-SOAK-002](generated/04-resilience-resources-release.md#tc-soak-002) | 24 小时十会话扩展压力 | FL-015、FL-006 | P2 | M4 | soak | 待决策 |
| [TC-SOAK-003](generated/04-resilience-resources-release.md#tc-soak-003) | 持续输出中高频 resize 与 CJK 输入 | FL-015、FL-002、FL-012 | P1 | M4 | soak | 待决策 |
| [TC-SOAK-004](generated/04-resilience-resources-release.md#tc-soak-004) | 上万请求的持续队列消费 | FL-015、FL-009、FL-014 | P1 | M3 | soak | 待决策 |
| [TC-SOAK-005](generated/04-resilience-resources-release.md#tc-soak-005) | 反复 Host 崩溃与重开不自动重放 | FL-013、FL-009、FL-015 | P0 | M3 | soak | 依据明确 |
| [TC-SOAK-006](generated/04-resilience-resources-release.md#tc-soak-006) | 锁屏与睡眠唤醒后状态重新核对 | FL-006、FL-013、FL-016 | P1 | M4 | soak | 依据明确 |
| [TC-SOAK-007](generated/04-resilience-resources-release.md#tc-soak-007) | 壁钟跳变不能把旧 Run 信号当作新证据 | FL-013、FL-009 | P1 | M3 | integration | 待决策 |
| [TC-SOAK-008](generated/04-resilience-resources-release.md#tc-soak-008) | 反复磁盘耗尽与恢复 | FL-013、FL-015、FL-009 | P0 | M4 | soak | 待决策 |
| [TC-SOAK-009](generated/04-resilience-resources-release.md#tc-soak-009) | 长时间隐藏会话与输出缺口 | FL-007、FL-015、FL-006 | P1 | M2 | soak | 待决策 |
| [TC-SOAK-010](generated/04-resilience-resources-release.md#tc-soak-010) | 后台缓慢响应时连续人工操作 | FL-013、FL-012、FL-015 | P1 | M4 | manual | 待决策 |
| [TC-SEC-001](generated/04-resilience-resources-release.md#tc-sec-001) | 消息正文不会在管理器 shell 中执行 | FL-001、FL-008、FL-013 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-SEC-002](generated/04-resilience-resources-release.md#tc-sec-002) | 终端预览控制序列没有非预期副作用 | FL-002、FL-007、FL-013 | P0 | M1 | windows_e2e | 待决策 |
| [TC-SEC-003](generated/04-resilience-resources-release.md#tc-sec-003) | 另一个 namespace 的会话不会被停止或清理 | FL-005、FL-013、FL-016 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-SEC-004](generated/04-resilience-resources-release.md#tc-sec-004) | 诊断信息不会意外公开启动环境中的密钥 | FL-013、FL-017 | P1 | M4 | windows_e2e | 待决策 |
| [TC-SEC-005](generated/04-resilience-resources-release.md#tc-sec-005) | 本机控制入口的调用范围可核对 | FL-010、FL-009、FL-013 | P0 | M3 | contract | 待决策 |
| [TC-SEC-006](generated/04-resilience-resources-release.md#tc-sec-006) | 错误和超长后端响应不能破坏管理器状态 | FL-013、FL-015 | P0 | M1 | contract | 待决策 |
| [TC-REL-001](generated/04-resilience-resources-release.md#tc-rel-001) | 干净原生 Windows 安装后完成双会话流程 | FL-017、FL-016 | P0 | M4 | release | 依据明确 |
| [TC-REL-002](generated/04-resilience-resources-release.md#tc-rel-002) | 缺少或不兼容的 psmux 给出可行动错误 | FL-017、FL-013、FL-019 | P0 | M4 | release | 依据明确 |
| [TC-REL-003](generated/04-resilience-resources-release.md#tc-rel-003) | 发行包与源码和依赖版本一致 | FL-017、FL-019 | P0 | M4 | release | 依据明确 |
| [TC-REL-004](generated/04-resilience-resources-release.md#tc-rel-004) | 稳定 tag 与同版本字符串的开发构建不混用 | FL-017、FL-019 | P0 | M0 | manual | 依据明确 |
| [TC-REL-005](generated/04-resilience-resources-release.md#tc-rel-005) | 升级中断后的数据与运行状态可恢复 | FL-017、FL-013、FL-011、FL-016 | P0 | M4 | release | 待决策 |
| [TC-REL-006](generated/04-resilience-resources-release.md#tc-rel-006) | 旧版本读取较新数据的回退边界 | FL-017、FL-013 | P0 | M4 | release | 待决策 |
| [TC-REL-007](generated/04-resilience-resources-release.md#tc-rel-007) | 卸载与清理的作用范围 | FL-017、FL-013 | P0 | M4 | release | 待决策 |
| [TC-REL-008](generated/04-resilience-resources-release.md#tc-rel-008) | 安装和数据路径包含中文空格 | FL-017、FL-001、FL-016 | P1 | M4 | release | 依据明确 |
| [TC-REL-009](generated/04-resilience-resources-release.md#tc-rel-009) | 纯本地测试 agent 可离线完成管理流程 | FL-017、FL-001、FL-010 | P1 | M4 | release | 依据明确 |
| [TC-REL-010](generated/04-resilience-resources-release.md#tc-rel-010) | 许可证与迁入来源材料完整 | FL-017、FL-019 | P0 | M0 | manual | 待决策 |
| [TC-REL-011](generated/04-resilience-resources-release.md#tc-rel-011) | Charm v2 迁入后构建基线可复现 | FL-019、FL-003 | P0 | M0 | release | 依据明确 |
| [TC-REL-012](generated/04-resilience-resources-release.md#tc-rel-012) | 平台声明只覆盖真实验证组合 | FL-017、FL-016 | P0 | M4 | manual | 依据明确 |
| [TC-REL-013](generated/04-resilience-resources-release.md#tc-rel-013) | 低内存宣传与测量范围一致 | FL-017、FL-015 | P0 | M4 | manual | 待决策 |
| [TC-REL-014](generated/04-resilience-resources-release.md#tc-rel-014) | 发布依赖升级触发相应回归 | FL-019、FL-017 | P1 | M4 | release | 依据明确 |
| [TC-REL-015](generated/04-resilience-resources-release.md#tc-rel-015) | 诊断和恢复说明可由新用户完成 | FL-017、FL-013 | P1 | M4 | manual | 依据明确 |
| [TC-REL-016](generated/04-resilience-resources-release.md#tc-rel-016) | 相同包多次启动与配置目录选择 | FL-017、FL-009、FL-013、FL-001、FL-016、FL-020 | P0 | M4 | release | 待决策 |
| [TC-DEFER-001](generated/04-resilience-resources-release.md#tc-defer-001) | Tab 内终端与管理导航的焦点合同 | FL-018 | P1 | M2 | manual | 待决策 |
| [TC-DEFER-002](generated/04-resilience-resources-release.md#tc-defer-002) | Tab 内终端资源与 VT 完整性 | FL-018、FL-015 | P1 | M2 | windows_e2e | 待决策 |
| [TC-PROP-001](generated/04-resilience-resources-release.md#tc-prop-001) | 随机生命周期操作保持 Session/Run 不变量 | FL-004、FL-005、FL-006、FL-013 | P1 | M2 | integration | 待决策 |
| [TC-PROP-002](generated/04-resilience-resources-release.md#tc-prop-002) | 随机参数编码保持直接启动边界 | FL-001、FL-016 | P1 | M1 | integration | 待决策 |
| [TC-PROP-003](generated/04-resilience-resources-release.md#tc-prop-003) | 分片方式不改变有效 UTF-8/VT 的最终屏幕 | FL-002、FL-007 | P1 | M1 | integration | 依据明确 |
| [TC-PROP-004](generated/04-resilience-resources-release.md#tc-prop-004) | 随机消息事件序列不夸大证据或改变目标 | FL-008、FL-009、FL-013 | P1 | M3 | integration | 依据明确 |
| [TC-PROP-005](generated/04-resilience-resources-release.md#tc-prop-005) | 配置和元数据往返保持身份与参数 | FL-001、FL-005、FL-011 | P1 | M2 | integration | 待决策 |
| [TC-PROP-006](generated/04-resilience-resources-release.md#tc-prop-006) | 随机异常终端字节有界且不产生管理操作 | FL-002、FL-013、FL-015 | P1 | M1 | integration | 待决策 |
| [TC-PROP-007](generated/04-resilience-resources-release.md#tc-prop-007) | 历史分页组合与固定快照范围一致 | FL-007、FL-005 | P1 | M3 | integration | 待决策 |
| [TC-PROP-008](generated/04-resilience-resources-release.md#tc-prop-008) | 并发发送调度不能把正文和提交交错 | FL-008、FL-009、FL-013 | P1 | M3 | integration | 依据明确 |

## 人工介入、待处理事项、通知与后台监测

| ID | 场景 | FL | 优先级 | 阶段 | 层次 | 规范 |
| --- | --- | --- | --- | --- | --- | --- |
| [TC-ATTN-001](generated/05-attention-notifications.md#tc-attn-001) | 可靠审批事件建立待批准事项并可定位来源 | FL-020、FL-005 | P1 | M2 | integration | 依据明确 |
| [TC-ATTN-002](generated/05-attention-notifications.md#tc-attn-002) | 可靠提问事件显示待回答并与审批原因区分 | FL-020 | P1 | M2 | integration | 依据明确 |
| [TC-ATTN-003](generated/05-attention-notifications.md#tc-attn-003) | 已退出运行的异常检查事项保留并可人工标记已检查 | FL-020、FL-011、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-004](generated/05-attention-notifications.md#tc-attn-004) | 未知 CLI 的静默和低活动不会制造人工介入状态 | FL-020、FL-009 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-005](generated/05-attention-notifications.md#tc-attn-005) | 普通输出和历史中的批准词语不冒充可信控制事件 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-006](generated/05-attention-notifications.md#tc-attn-006) | 工作台有界终端表单规则只显示疑似需要处理 | FL-020、FL-009 | P1 | M2 | contract | 依据明确 |
| [TC-ATTN-007](generated/05-attention-notifications.md#tc-attn-007) | 人工介入状态与存活执行及消息回执分别保持 | FL-020、FL-008、FL-009 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-008](generated/05-attention-notifications.md#tc-attn-008) | 结果提醒与阻塞待处理分离且不从空闲推断完成 | FL-020、FL-014 | P1 | M2 | integration | 依据明确 |
| [TC-ATTN-009](generated/05-attention-notifications.md#tc-attn-009) | 事件来源绑定与不匹配身份拒绝合同 | FL-020、FL-005、FL-010 | P0 | M2 | contract | 待决策 |
| [TC-ATTN-010](generated/05-attention-notifications.md#tc-attn-010) | 缺少字段未来版本和非法事件类型得到明确结果 | FL-020 | P0 | M2 | contract | 待决策 |
| [TC-ATTN-011](generated/05-attention-notifications.md#tc-attn-011) | 提醒载荷长度和中文编码边界 | FL-020、FL-015 | P1 | M2 | contract | 待决策 |
| [TC-ATTN-012](generated/05-attention-notifications.md#tc-attn-012) | 同一事件重送和重复观察不新增事项或重复提醒 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-013](generated/05-attention-notifications.md#tc-attn-013) | 相同文字的独立审批请求分别保留 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-014](generated/05-attention-notifications.md#tc-attn-014) | 同一 Run 的多个待处理事项逐项结束 | FL-020 | P1 | M2 | integration | 依据明确 |
| [TC-ATTN-015](generated/05-attention-notifications.md#tc-attn-015) | 旧事件晚到不会重新打开已经解决的请求 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-016](generated/05-attention-notifications.md#tc-attn-016) | 同事件身份但载荷冲突不得静默覆盖 | FL-020 | P0 | M2 | contract | 待决策 |
| [TC-ATTN-017](generated/05-attention-notifications.md#tc-attn-017) | 重连时核对快照并明确缺口和信号时效 | FL-020、FL-013 | P0 | M2 | integration | 待决策 |
| [TC-ATTN-018](generated/05-attention-notifications.md#tc-attn-018) | 仅事件通道断开不会把待处理事项标成已解决 | FL-020、FL-005、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-019](generated/05-attention-notifications.md#tc-attn-019) | Run 退出使交互请求失效但不吞掉异常待检查事项 | FL-020、FL-005、FL-011、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-020](generated/05-attention-notifications.md#tc-attn-020) | Agent 重启后旧提醒不能指向新运行上下文 | FL-020、FL-005、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-021](generated/05-attention-notifications.md#tc-attn-021) | 重命名排序和关闭视图后提醒仍定位原会话 | FL-020、FL-004、FL-005 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-022](generated/05-attention-notifications.md#tc-attn-022) | 底层 pane 或 PID 标识复用不接管旧提醒 | FL-020、FL-005、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-023](generated/05-attention-notifications.md#tc-attn-023) | 点击提醒仅导航查看且在激活时重新核对对象 | FL-020、FL-005、FL-012、FL-013 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-024](generated/05-attention-notifications.md#tc-attn-024) | 已查看和关闭系统横幅不解决审批或提问 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-025](generated/05-attention-notifications.md#tc-attn-025) | 解决事项必须关联具体请求及可接受证据 | FL-020、FL-008、FL-014 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-026](generated/05-attention-notifications.md#tc-attn-026) | 稍后提醒的到期取消与重复操作边界 | FL-020、FL-015 | P1 | M2 | integration | 待决策 |
| [TC-ATTN-027](generated/05-attention-notifications.md#tc-attn-027) | 隐藏和静音的范围不会被解释为 Agent 已处理 | FL-020 | P1 | M2 | integration | 待决策 |
| [TC-ATTN-028](generated/05-attention-notifications.md#tc-attn-028) | 时钟回拨和睡眠唤醒不会复活旧事项或集中刷屏 | FL-020 | P1 | M3 | windows_e2e | 待决策 |
| [TC-ATTN-029](generated/05-attention-notifications.md#tc-attn-029) | 简约标记和按需待处理列表在支持尺寸下可辨认 | FL-020、FL-003、FL-004、FL-016 | P1 | M2 | manual | 依据明确 |
| [TC-ATTN-030](generated/05-attention-notifications.md#tc-attn-030) | 多会话同时请求时按策略合并通知但保留独立事项 | FL-020、FL-004、FL-015 | P1 | M2 | integration | 待决策 |
| [TC-ATTN-031](generated/05-attention-notifications.md#tc-attn-031) | 会话 B 请求介入时不打断 A 的键盘和中文输入 | FL-020、FL-002、FL-012、FL-016 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-ATTN-032](generated/05-attention-notifications.md#tc-attn-032) | 全屏 attach 隐藏管理界面后仍可接收其他会话事件 | FL-020、FL-002、FL-012 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-ATTN-033](generated/05-attention-notifications.md#tc-attn-033) | 待处理导航快捷键与 Agent 自身按键保持边界 | FL-020、FL-004、FL-012、FL-016 | P0 | M2 | windows_e2e | 待决策 |
| [TC-ATTN-034](generated/05-attention-notifications.md#tc-attn-034) | 审批提醒存在时普通队列指令不得进入审批菜单 | FL-020、FL-008、FL-009、FL-012 | P0 | M3 | integration | 依据明确 |
| [TC-ATTN-035](generated/05-attention-notifications.md#tc-attn-035) | 桌面声音和完成信息默认关闭且开关独立 | FL-020 | P1 | M2 | integration | 依据明确 |
| [TC-ATTN-036](generated/05-attention-notifications.md#tc-attn-036) | Windows 本地通知实际显示并能激活正确事项 | FL-020、FL-005、FL-016、FL-017 | P0 | M2 | windows_e2e | 待决策 |
| [TC-ATTN-037](generated/05-attention-notifications.md#tc-attn-037) | 通知被禁用或免打扰时待处理记录仍可查 | FL-020、FL-016 | P1 | M2 | windows_e2e | 待决策 |
| [TC-ATTN-038](generated/05-attention-notifications.md#tc-attn-038) | 通知出口报错不回滚已持久化的待处理事项 | FL-020 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-039](generated/05-attention-notifications.md#tc-attn-039) | 通知 API 接受不等于用户已读或已处理 | FL-020、FL-008 | P0 | M2 | integration | 依据明确 |
| [TC-ATTN-040](generated/05-attention-notifications.md#tc-attn-040) | 通知出口缓慢或挂起时处理有界且输入继续 | FL-020、FL-012、FL-015 | P0 | M2 | integration | 待决策 |
| [TC-ATTN-041](generated/05-attention-notifications.md#tc-attn-041) | 管理器退出且无消费者时不承诺持续监测 | FL-020、FL-006、FL-007、FL-015 | P0 | M2 | windows_e2e | 依据明确 |
| [TC-ATTN-042](generated/05-attention-notifications.md#tc-attn-042) | UI 退出后共享 Host 接收提醒而非依赖 TUI 重绘 | FL-020、FL-006、FL-009、FL-015 | P0 | M3 | windows_e2e | 依据明确 |
| [TC-ATTN-043](generated/05-attention-notifications.md#tc-attn-043) | 已声明的主动 hook 路径可选且能力范围可核对 | FL-020、FL-001、FL-010、FL-015 | P1 | M3 | contract | 待决策 |
| [TC-ATTN-044](generated/05-attention-notifications.md#tc-attn-044) | 多 TUI 和 Host 启动竞争不会形成未协调的重复提醒者 | FL-020、FL-005、FL-009、FL-015 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-045](generated/05-attention-notifications.md#tc-attn-045) | 事件持久化前崩溃不会返回虚假可靠接收 | FL-020、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-046](generated/05-attention-notifications.md#tc-attn-046) | 事项落盘后通知发送前崩溃可恢复待处理记录 | FL-020、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-047](generated/05-attention-notifications.md#tc-attn-047) | 系统发送后回执未记录的崩溃不伪造 exactly-once | FL-020、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-048](generated/05-attention-notifications.md#tc-attn-048) | 接收者停止期间的事件缺口不能伪造成连续监测 | FL-020、FL-007、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-049](generated/05-attention-notifications.md#tc-attn-049) | 未处理事项容量边界与满载恢复 | FL-020、FL-015、FL-013 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-050](generated/05-attention-notifications.md#tc-attn-050) | 数据库锁或测试盘满时不丢已确认事项 | FL-020、FL-013、FL-015 | P0 | M3 | integration | 待决策 |
| [TC-ATTN-051](generated/05-attention-notifications.md#tc-attn-051) | 提醒文本和激活参数按数据处理不执行命令 | FL-020、FL-005、FL-013 | P0 | M2 | contract | 待决策 |
| [TC-ATTN-052](generated/05-attention-notifications.md#tc-attn-052) | Windows Terminal BEL 可选提醒经 psmux 传递并尊重用户设置 | FL-020、FL-002、FL-016 | P1 | M2 | windows_e2e | 待决策 |
| [TC-ATTN-053](generated/05-attention-notifications.md#tc-attn-053) | 提醒开启前后的全进程树和事件驱动资源基线 | FL-020、FL-015、FL-016 | P1 | M3 | windows_e2e | 依据明确 |
| [TC-ATTN-054](generated/05-attention-notifications.md#tc-attn-054) | 提醒可测阶段的延迟预算与系统展示分离 | FL-020、FL-015、FL-016 | P1 | M4 | windows_e2e | 待决策 |
| [TC-ATTN-055](generated/05-attention-notifications.md#tc-attn-055) | 10 会话八小时提醒长稳覆盖重复乱序与界面切换 | FL-020、FL-013、FL-015、FL-016 | P0 | M4 | soak | 待决策 |
| [TC-ATTN-056](generated/05-attention-notifications.md#tc-attn-056) | 状态轨迹属性检查保持身份和人工处理语义 | FL-020、FL-005、FL-009、FL-013 | P0 | M3 | unit | 依据明确 |
| [TC-ATTN-057](generated/05-attention-notifications.md#tc-attn-057) | 事件与激活输入的有界模糊测试 | FL-020、FL-005、FL-013、FL-015 | P0 | M3 | contract | 待决策 |
| [TC-ATTN-058](generated/05-attention-notifications.md#tc-attn-058) | 发布包通知注册升级回退与失效激活的范围 | FL-020、FL-013、FL-016、FL-017 | P0 | M4 | release | 待决策 |
