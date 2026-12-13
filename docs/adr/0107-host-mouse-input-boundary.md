# ADR-0107：主终端鼠标输入边界与 Windows 缓冲区所有权

日期：2026-12-13。状态：接受／实现，Windows局部原生复验与原demo离线交付完成；完整桌面／实体鼠标另验。关联 FL-018、FR-11，补充 ADR-0016／0098；不改变 native terminal、Session／Run 或启动合同。

## 问题与决定

用户报告普通终端命令行偶发出现 `7;10M`、`M[<35;20;9M`。这些内容可以由主终端鼠标协议损坏产生，不应送成目标 shell 的键盘文字。确定性回放定位到固定 Ultraviolet 输入边界的两个缺陷：已识别 SGR 鼠标前缀在 Escape 超时后被提前消费；Windows 生产者发送借用缓冲区后立即重用，接收方尚未复制时内容可能改变。

沿用固定 `github.com/charmbracelet/ultraviolet v0.0.0-20261008173134-6b8d4baf91b4` 的 MIT 源码，增加可复现本地补丁与根模块 replace，不升级依赖。Windows 发布每包独占字节；解析器对已识别 `ESC[<` 保持鼠标协议边界，跨原 Escape 超时等待后续坐标。最多保留64字节，超长片段丢弃至协议边界，不累计无界输入。完整报文继续使用原 decoder。

不能按 `7;10M` 等文字特征过滤用户输入；用户实际键入／粘贴同样文字必须逐字保留。普通键、独立 Escape、bracketed paste 继续原合同。只有裸 ESC／ESC[ 已超时的歧义仍沿上游键盘语义，本修复不承诺猜测任意长时间断开的原始来源。

## 维护与验证

保留上游许可证、完整原测试、原 ZIP／H1、补丁、分片器和逐文件摘要。沿用固定 Go AST 顶层声明分片，生产文件仍≤500行；不手改生成文件。发行物收录 Ultraviolet 原 MIT LICENSE。CI 对源码清单及根 replace 核验，并从父模块依赖图执行嵌套 UV 原测试；Tea 原测试另验。workflow 修改不是其已执行的证据。

回归分别覆盖确定性缓冲区交接、超时拆包、实际 Tea 输入循环、相似普通文字／粘贴、过长报文恢复、独立 Escape 和所有快速拆包位置。Windows 专项仅在私有 ConPTY／Console 中运行；不使用用户 shell、历史或剪贴板。测试驱动错误与失败必须保留，不把伪终端字节注入等同原生鼠标 INPUT_RECORD。

[实际报告](../testing/results/2026-12-13-mouse-input.md)记录 RED→GREEN、原生范围、失败与清理。没有修改 psmux runtime、元数据 schema、鼠标转发权限或添加第二输入框；不提升完整 Windows Terminal／实体鼠标／IME／真实 Agent 接受。
