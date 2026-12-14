# 固定 v2 分发输入

此分支只为公开 Alpha 7 的只读 CI 交付静态依赖，不是产品安装包或 Release。

输入包仅含固定三文件 runtime、Go 模块与标准库许可、Rust vendor 许可原文和索引、两个本地 Rust crate 的原许可，以及对应 psmux 完整源码 ZIP。没有账号凭据、会话数据、个人设置或 asd 程序。518 文件／7193335 字节；逐文件摘要见 distribution-inputs.json。

Rust 索引覆盖固定 vendor 归档的 247 个依赖（含特定目标的超集），保留 464 份 notice；三个 crate 的原归档未带许可，按各自 Cargo VCS 精确提交补 workspace 原文，两个 GNU 目标包明确记录共享上游 winapi notices 的来源。该索引不声明它们全部被 Windows 链接，也不是完整法律审计。固定 vendor SHA256 为 841d1c40d70fcd9fe95052032652bdf3a3ea4615253a3c8c60652850d82cd699。

runtime、源码 ZIP 和 28 模块 Go 索引与前一输入字节完全相同。本次仅补静态许可。依据为主分支 ADR-0098、0103、0072 及 docs/testing/results/2026-12-14-alpha7-release.md；原始许可原文保留。CI 继续核验输入 SHA256、源码 ZIP、实际程序 runtime 合同和模块 notice 集；不授予 CI 写权限，不传签名下载链接。公开 Release 仍须所有门禁通过。
