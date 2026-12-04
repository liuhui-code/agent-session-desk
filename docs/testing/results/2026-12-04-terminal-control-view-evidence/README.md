# 控制／画面调度结构证据

基线ca51b60，仅自有Unix shell／原psmux AppState／TCP及公开合成协议控制。无Windows连接、用户会话、剪贴板／安装变更或用户终端数据；不记录终端正文／输入／内容hash，源码与产物摘要仅用于复现构建。

`ping-red`是前一实际服务不接受ping；`result-binding-red`证明旧decoder接受缺binding的结果；`go-probe-interface-red`仅API编译RED。`first-build`保留首次Rust实现的编译错误。`health-green-and-compatibility`发现混合尺寸测试前提错误，`mixed-geometry-diagnostic`记录legacy120×32／bound200×60，修正测试等待resize而非修改产品策略。

`health-binding-green`是复制／clean误并行造成缺失binary的失败，不是GREEN；`health-binding-final-green`才是已串行保存的实际服务与完整局部回归。`main-delay-green`为实际Main注入900ms后pong与完整checkpoint结果分离；`health-not-view-progress`为25次pong不延长未ACK5s期限、原shell仍可输入。最终完整Go/race与冻结source、normal/service/delay/fault区别分别另存，不能混为一个runtime验收。

仅fixture注册服务；Main-delay fixture另加明确有界等待，既不替换VT也不交付用户。正常包仅编译候选模块，仍不注册v2／base。最终清单以大小／SHA逐项核对，gzip mtime=0；记录失败与通过分别保留，不覆盖失败。范围与剩余门禁见[报告](../2026-12-04-terminal-control-view-scheduling.md)。

`go-all-space-failure/go-race-space-failure`保留初次磁盘耗尽失败；清理只发生在相关build终态且产物保存后，普通/race改为串行并限制包并行。`go-all/go-race-before-wake-owner`是修复迟到wake额度前各2650通过的冻结记录，不冒充最终模块验证。`wake-owner-replay-red`用真实旧模块及公开工具重放额度提前释放；`wake-owner-final-green`保持72B直到最后wake引用销毁。RPC布局占位不替代native服务，只有该所有权性质在探针范围。首次探针缺模块的编译错误另存，不当行为RED。

最终`go-counts.json`：普通／race各2650项通过、2项Windows条件skip，23包通过／4包无测试；`source-frozen.json`856份输入前后不变，normal/service/delay169成员、fault170成员，Cargo.lock保持。98份归档共1,055,753字节，逐项大小／SHA核对通过，敏感模式无命中；正常／四角色构建与Windows交叉产物摘要见`build-products.json`。全部门禁及原生Windows均未因此整体完成。
