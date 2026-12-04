# 终态提交：结构证据

[主报告](../2026-12-04-terminal-endpoint-first-cause.md)，基线f84890d。只使用自有Unix后端、合成shell／loopback；无Windows连接、用户安装／会话／clipboard或原始用户终端数据。源码／二进制摘要不是用户内容摘要。

- `native-refusal-red/green`：真实Main拒绝原writer生命周期，外层交接竞争把stale-scope覆盖为producer-ended；临界区提交后保留。只重建隔离pane，之后验证其新shell继续可用。
- `ingress-refusal-final-red/green`：原reader拒绝格式合法的外来binding，在Main等待／收尾竞争中原control-order被producer-timeout覆盖，修后保留。`wrong-expectation`另存最初预期control-binding的夹具错误，不改产品分类。
- `capture-*`／`reader-*`为逐步实现的两份中间source manifest及runtime/state覆盖，其他模块沿基线；最终以`final-*`九角色及`verified-native-products.json`为准。测试只延迟原线程，不替换AUTH／Main／VT／scope或结果通道，不注册生产入口。
- `failure-probe-final`为实际Shared/state方法和明确RPC布局占位，覆盖同锁拒绝与等待EOF、迟到工作拒绝、正常EOF与非终止结果值；不当作真实输入／Agent／Windows。
- `deadline-probe`首次失败来自旧close回调计数假设；final改为关闭前不能超时／撤权、关闭后不得凭空出现failure，原ACK／capture约束保留。实际Output和受控2s loopback仍GREEN，不替代全部30s／慢sink门禁。首次failure probe的unused-import警告单列，已去掉。
- `all/race`及go-checks为最终2670 pass／2 Windows条件skip；793份Go输入前后不变。Windows build-tag范围未执行，cross-build不代表Windows运行。catalog只验证设计，不执行产品测试。
- `windows-products`、九角色源码／产物摘要及版本均已核对。`cache-cleanup`仅可重建的旧隔离编译缓存，二进制／源码／日志保留；不触及当前构建或用户目录。

最终99份归档共672,831字节，清单逐项大小／SHA与gzip完整性复核通过；无敏感签名／认证模式命中。manifest不含本README和自身；隔离后端路径进程审计0匹配，无强制清理。完整base、输入／事件／credit、行delta、资源和Windows门禁仍未完成。
