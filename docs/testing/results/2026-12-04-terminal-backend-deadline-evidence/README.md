# 后端绝对期限：结构证据

基线`3bfb17d`，完整范围见[报告](../2026-12-04-terminal-backend-deadlines.md)。仅自有Unix shell及公开合成loopback，无用户终端正文／输入／clipboard／内容hash，没有Windows连接或部署。构建输入和产物SHA仅用于源码／二进制复核。

- `control-handoff-red`是原真实服务在单个在途ping交接下错过ACK期限的RED；`control-handoff-reason-green`为首次不再shutdown Read后的局部GREEN，最终版本沿`deadline-native-targeted`及all／race。
- `read-interrupt-lost-reason`保留首次Read中断导致最终typed原因不可见的失败，之后撤掉该中断。不是协议错误必达证明。
- `harness-pid-format-unavailable`、`deadline-check`的沙箱loopback拒绝、`initial-all-publish-fixture-failure`分别是夹具格式假设／环境限制／错误暂停首bind；不能当产品RED。修正夹具只在`!r.first`时暂停，最终证据沿`publication-native-targeted`和all／race。
- `handoff-check`使用实际state/watch/IO/Cell及pool，RPC／Reply布局明确占位，真实loopback只验证有界2s写出与独立撤权；不能替代30s完整view、原AUTH／Main／VT或Windows测试。`handoff-wake`只证实际Notify租约生命周期。
- `handoff-*-prepare/build`及manifest固定各角色的真实源成员。`final-*`是中间监督迭代，`handoff-publish`缺首次保护是失败夹具；最终使用`handoff-publish-fixed`。最终七角色产物以`verified-native-products.json`为准，不能只凭文件名取最新二进制。
- `all`／`race`及`go-checks.json`是最终完整Go回归；`initial-go-checks`单列失败。两个Windows条件skip与build-tag未执行范围见报告；目录工具不执行产品测试。
- `windows-products.json`记录本轮Go和Rust交叉构建，未执行Windows。无runtime profile、SQLite、TOML或依赖升级，无用户安装／会话变化。

归档已按清单独立核对大小／SHA256及gzip完整性；清单不包含本README和自身。未完成的input/event／整体credit／delta／UI／资源及Windows门禁继续开放。

最终119份归档共882,727字节；普通与race各2668 pass／2 Windows条件skip，792份Go输入无变化。最终Go回归对旧后端再现RED；7种最终角色与Windows交叉构建摘要已核对。隔离后端路径审计0匹配，无强制清理；不扩大为用户环境结论。
