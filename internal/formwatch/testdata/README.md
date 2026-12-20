# Codex 真实表单的受控帧

来源：本机真实 `codex-cli 0.173.0`，二进制 SHA256 `e520b31380cd74fbe0b1cc5d353955fd5b42de274963833dbd9fccea7cdd2c1e`；同版本官方 tag `rust-v0.173.0` 的源码 commit `fcff6f6317b59220fa4a928b10c8f75cc706960d`。这是运行真实 CLI 产生的画面，不是手写一个相似菜单。

全新 CODEX_HOME、无凭据、独立临时项目、`--no-daemon`；本机 loopback 假模型仅给出公开的 exec_command 或 request_user_input 事件，**不调用云模型**。授权表单只取消；选择题只在本测试内提交固定 First。产品观察链没有发送答案。没有用户表单、日常会话或项目文件。

受控 PTY 为 120×32。VT 字节经已发布 psmux-source.zip 内匹配的 vt100-psmux parser 转为可见格、光标隐藏及坐标，行合并为 runs；颜色不在本夹具的验证范围。原始输入行、临时 cwd、推广提示均置为等宽空格，不改表单格坐标。程序 banner、表单与普通输入区保留；可检查对比及复现脚本见[报告](../../../docs/testing/results/2026-12-03-codex-form-reminders.md)。不保存或提交原始 VT、用户输入、认证或 Agent 事件存档。

`approval` 为命令授权，`question` 为 Plan 选择题；`after`／`question-after` 为取消后，`question-answered` 为受控选择题回答后，`idle` 为普通 composer。测试通过真正的 Go psmux 解码／Model.Update／Companion.Publish 重放，而不是把这些帧伪称为 Windows ConPTY 执行。

Codex 官方源码为 [Apache-2.0](https://github.com/openai/codex/blob/fcff6f6317b59220fa4a928b10c8f75cc706960d/LICENSE)；没有复制上游 Rust 产品代码或素材。测试 parser 的 MIT 来源沿既有 psmux 复用清单；iTerm2 仅供研究，没有复制其 GPL 产品代码。
# DevEco 合同夹具（2026-12-16）

`deveco-contract-*.txt` 是源码派生的人工合同输入，**不是运行 DevEco 的终端捕获**；中文问题／命令为公开合成内容。覆盖 permission、窄窗水平按钮换行、question、Review、Always allow、Reject permission。UI／pet 回归将这些输入装入原生帧协议替身，不等于 Windows／ConPTY 或真实 CLI 联调。

参考第三方镜像 [CarSmallGuo/deveco-code](https://github.com/CarSmallGuo/deveco-code/tree/0.1.0-TD.4)，读取日期 2026-12-16：

- `packages/opencode/src/cli/cmd/tui/routes/session/permission.tsx` SHA256 `1d2c88732f70b725caf8d0355bd9206cd12a2e5accd8a351d5235d6ab2394bdf`。
- 同目录 `question.tsx` SHA256 `165b4d96f9ef4c67e3f4a9f8f8497e3c00c0867ff65654c6351acd5337449396`。
- `component/border.tsx` 的 SplitBorder 为 `┃`；session route 在 pending 时以表单替换普通 composer，sidebar 为独立右侧区域。

只参考可见文字／结构，未复制 Solid／OpenTUI 源码或引入其依赖。官方 npm `@deveco/deveco-code@stable` 本次查询为 `0.3.1-stable`，包装 MIT LICENSE 为 Copyright (c) 2025 opencode；镜像分支与官方 stable 的对应关系未证实，不能互换证据。

# 华为 CodeAgent 合成提问夹具（2026-12-20）

`codeagent-question-synthetic.txt` 从公开的第三方替身提问布局推导，问题和选项为合成内容。它覆盖 `AskUserQuestion`、带唯一高亮的编号组和专用操作条。它与真实 CLI 捕获分别记录。[AI HUB-Huawei 固定替身，提交 fbf9e9c4](https://github.com/TianLin0509/ai-hub-huawei/blob/fbf9e9c464c07a2c3d2c9e7ad10d1c952612b630/tests/fixtures/codeagent-permission-standin/fake-permission.js)。
