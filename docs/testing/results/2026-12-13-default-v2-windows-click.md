# 默认 v2 与 Windows 真实点击

日期：2026-12-13。关联 [ADR-0098](../../adr/0098-default-v2-terminal-runtime.md)，FR-02/03/04/11/12、FL-002/005/015/016/017/018。用户本轮明确要求普通启动默认 v2 并在 Windows 实际点击。实现、验证及桌面证据随实际执行补充，不代表全产品／发布接受。

## 默认切换与 TDD

普通无 tag 与显式 `transportv2runtime` 选择相同固定 v2 psmux；原 `compactruntime` 保留。运行包摘要校验、原生身份检查、坏能力／绑定拒绝和跨 runtime 的 updater 拒绝不放宽。新包使用新目录，不覆盖日常安装或用户会话。

默认构建首次执行 `TestV2RuntimeProfileHasAnIndependentPinnedContract` 明确 RED：`default and explicit v2 profiles must exercise ordinary v2 entry`。随后只切默认协议与共享固定指纹；相同测试及六个协议兼容／硬失败子测试 GREEN。新 tag 覆盖范围让该固定合同也在无 tag 套件执行。

本机初始 PATH 无 Go，已按官方 JSON 清单核验并恢复 Go 1.27.4 至隔离 build 目录。最初 `.sha256` URL 返回 HTML，被摘要断言拒绝，未执行未核验工具链。DeepSeek 仅进行了七份公开源码的只读测试清单检查；其自动校验报 `go: command not found`，由 Codex 接管，未应用外部补丁。

完整回归首轮因临时 Go 工具链目录被 `go test ./...` 扫描而出现工具链自带 fixture 的构建错误；该轮已终止（自有 Go 进程 SIGTERM），原日志保留。隔离构建目录后重新执行，不将该轮计为产品测试结果。

## Windows 前置

此前 8 小时为 a06c55f8 产品／3653de99 测试，实际北京时间 00:00:24–08:00:26 通过，exit 0、fail/skip 0、私有映像剩余 0。属于旧验收构建，本轮不重计。

本轮新独立目录与 Interactive/Limited 预检任务已建立。2026-12-13T02:13:37Z 的只读预检观察 session 9、输入桌面 Default，零点击、零剪贴板 API；这只证明当时可访问桌面，不等于后续动作已通过。原 SSH 会话的 query.exe 不存在，保留为驱动前置失败，不改变系统配置。

## 当前状态

完整回归、普通无 tag 整包及真实点击流程待本轮执行后登记。339 项 catalog 的 designed/not_run 基线保持，实际局部结果单列。
