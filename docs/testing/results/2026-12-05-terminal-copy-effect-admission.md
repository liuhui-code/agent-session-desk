# ADR-0097：配置复制动作的效果准入与权限代次

基线 `06afefef`，保留 updater、会话删除、compact、键盘与既有传输提交。本轮只在隔离 Unix PTY／loopback 夹具执行，不连接 Windows、不读取用户会话或剪贴板、不执行外部复制命令、不推送／发布。

## 实际修改

[合同与兼容矩阵](../../TERMINAL_TRANSPORT_COPY_POLICY.md)／[ADR-0097 §4.37](../../adr/0097-bounded-terminal-transport-and-independent-health.md#437-配置复制动作按效果准入实施中)记录候选边界：非空 `copy-command` 不再禁用所有复制键盘操作，原生无外部效果的导航／搜索可执行；可能 yank 或执行任意 callback 的绑定仍在执行前拒绝，不临时改成宿主复制。配置绑定的 Command clone 从原池预付，`copy-command` 实际值变化递增原 authority，修正 Shift token 的原生复制路由。没有新增 wire、能力位、worker、外部执行器、配置迁移或总额度。

实现入口：`transport_copy_policy.rs`、`transport_copy_interaction.rs`、`input_operation.rs`；`candidate.patch` 中 config／CLI 两个 setter。前端现有 Session/Run/pane／删除代次、输入 FIFO、copy pointer 的原 release 预付与单次可靠 host 投递均保留。

## RED → GREEN 与合成范围

原始根 `/private/tmp/asd-v2-copy-command-20261205`，压缩证据见[索引](2026-12-05-terminal-copy-effect-admission-evidence/README.md)。各冻结后端来自固定上游及独立 prepared source；主候选以外的压力／旧实现版本不互相覆盖。

| 原始记录 | 实际证据 |
| --- | --- |
| 01 → 06／12／33 | 旧版本外部 copy-command 导致普通 Down 也 `mode-refused`；候选保留导航。最终 33 包含搜索中的 `x`（实际配置为 yank）和 `y`、搜索确认、移至顶行、选行；`jy`／Enter／D／x 拒绝时光标、选区、buffer、spy 计数不变，原 shell PID 之后仍可输入 |
| 07 → 12／33 | 实际旧 copy send-keys 把 `S-y` 当字面文本，落到 `y` yank 并退出复制；共用 token 分类后保持复制和选区，无 host 事件。实际配置 `S-Down → cursor-left` 只向左一格，未变成普通 Down |
| 15 → 20／33 | 旧 setter 空→非空→空后，新 checkpoint 可错误恢复旧 gesture；新 setter 拒绝原 up 为 `mode-stale`。同值保存的正向控制仍成功，不误撤权 |
| 16 → 24／35 | 相同真实有限绑定、相同 test-only 原池占满夹具：原实现仍执行；新实现在 clone 前返回 `native-capacity` 和 credit，原光标／copy／spy 不变，连接可继续 checkpoint |
| 23 → 28／33 | 原有限绑定实际同步调用空 `pane-set-clipboard`／`pane-mode-changed` hook，导致 yank 或退出；新实现执行前 `mode-refused`，copy／选区／buffer 不变。显式空 hook 安全地证明真实回调分支，未运行外部程序 |

每个 copySpyFixture 首先沿真实 legacy 路径 yank 一次，独立 spy 必须计数 1，之后才配置外部命令／进入 v2，防止“没有调用”只是夹具失效。spy 只写计数；host NextEvent 用有界等待确认没有新增事件。容量压力只占逻辑池、不申请等量 RSS；不能拿它证明物理内存预算。

### 夹具与工具失败

- 11 首次用 CLI bind-key 未给正确目标，夹具命令失败；12 改为显式临时 `PSMUX_CONFIG_FILE`，沿原配置解析器加载。没有为该夹具错误改产品语义。
- 33 命令在导入固定 Go PATH 之前尝试 gofmt，shell 报找不到命令；后续已导入环境并格式化，完整门禁记录最终输入摘要。这不是产品 RED。
- 34 在压力构建尚未结束时检查完成标记，断言拒绝冻结；其后测试因目标映像不存在失败。保留此工具失败，待原构建真实结束后冻结，35 才是有效 GREEN；未使用旧映像或忽略失败。
- 补齐私有 fixture manifest 的 `copy_binding_pressure` 和 `view_notify_advertised` 字段。37／38 重新生成审计树，39 逐项证明各 219 个实际源码文件与原冻结构建树完全相同；仅 manifest 元数据补全，不以新 metadata 冒称重新编译。
- 沙箱内精确映像审计的 ps 被拒；最终只读审计单独记录，不把失败当作进程不存在。
- 首次内联归档脚本被 Python 以非 UTF-8 输入拒绝，尚未创建证据目录；随后 Git add 因缺该目录停止，未暂存或提交。改用纯 ASCII 归档脚本、单独写中文说明并逐份解压核对后才重新提交；不把这次打包工具失败算作产品失败。

## 完整门禁与构建

36 最终普通 262.864s／race 292.225s，均退出 0；各 3076 pass／2 个 Windows 条件 skip，1324 顶层 pass，23 个测试包通过、4 个无测试包。两项 skip 为 `TestWindowsLaunchEnvironmentAndScriptBoundary` 与 `TestWindowsCommandPATHEXTOrderAndMissingPATH`，没有把 Unix 后端执行算作 Windows。vet 1.503s、module verify 2.592s 通过；961 个 Go/module 输入、34 个冻结 native 角色前后完全一致，不把普通和 race 的通过数相加。

主候选／session／copy／wheel／notify 共用本轮冻结映像；正常构建与新增 binding-pressure 也是本轮产物，其余故障角色沿既有固定来源，不能把 34 个角色均称为新编译。41 独立正常入口门禁证明本轮正常源不公布／不注册 v2，正常与私有注册源使用独立 Cargo target。

110 个自有 Rust 模块最大 482 物理行，prepared 最终三个构建树及两个 manifest 审计树各 219 个来源文件摘要匹配，patch／模块与仓库一致，Cargo.lock 未改变。Rust 格式、Go／Python／PowerShell 500 行、catalog 339 设计结构和 diff 检查通过；catalog 未执行产品用例。

正常未注册 psmux Windows release 交叉构建 7m34s，9,914,368B，PE AMD64，SHA256 `0a4fd2c22b38db1e41d2fac12d349825d7136c32ddb9312db6c7cf4e4355665d`。四个 Go Windows 目标 asd／asd-fixture／asd-launch／asd-pet 构建通过，完整摘要见 manifest；asd.exe 27,520,512B，SHA256 `986d50b9469d2a86b9f63aa60d8575bd12de9f3b89c99d6ae2bf5ce3b4f6f5f2`。均为记录的未提交源码构建，不是 Windows 执行或便携包验收。

测试结束只读精确映像审计：32 个去重冻结路径，0 匹配；没有读取 argv 或执行清理。这不代表完整 OS 子进程或 Windows PID/FILETIME 清理验收。

## 来源与范围

仍以既有固定 psmux 源 ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767` 和 compact 基线准备，原 MIT 声明保留；无新依赖、未复制 iTerm2／tmux 实现。成熟终端对照与已接受的按模式／效果执行、授权与回执分离原则沿用 ADR-0097 固定来源。本轮不是新的上游版本评估。

## 剩余完成条件

- B 的其余复杂配置／原生 hook 和完整资源／公平性，尚不能宣称所有用户代码均有界。非空外部 copy-command 的实际 yank 和 pointer 起始继续明确拒绝。
- A 的物理堆／RSS／OS 资源、1/5 会话／500×200／30 分钟和完整慢 Main／native／host 公平性矩阵仍开放。
- C 仍为变化通知＋完整 checkpoint；真实已 ACK 基线行替换 delta、原子装配、有限 resync 未完成。
- D 的 Windows 键鼠／IME／ConPTY、真实宿主剪贴板、portable runtime profile／升级回退和两个独立 8 小时闲置场景未执行。用户纯闲置 timeout／freeze 不因本轮局部通过而宣称修复。

正常 runtime 不注册 v2，默认 selector 不变；未推送／发布或修改用户安装。339 catalog 用例仍保留设计状态。
