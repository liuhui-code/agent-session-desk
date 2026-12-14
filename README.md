# 固定 v2 分发输入

此分支只为公开 Alpha 7 的只读 CI 交付静态依赖，不是产品安装包或 Release。

输入包包含固定的三份 terminal-runtime 文件、第三方许可证和对应 psmux 完整源码 ZIP；没有账号凭据、会话数据、个人设置或 asd 程序。48 个文件／6189022 字节，摘要与逐文件清单见 distribution-inputs.json。

依据为主分支 ADR-0098、0103、0072 及 docs/testing/results/2026-12-14-alpha7-release.md；psmux 为 MIT，原始许可证与依赖 notices 随包保留，完整发行许可审计仍开放。CI 继续核验固定 SHA256、源码 ZIP、实际程序 runtime 合同和模块 notice 集；不授予 CI 写权限，不交付签名下载令牌。公开 Release 仍须所有门禁通过。
