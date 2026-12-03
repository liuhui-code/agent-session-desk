# 共享保留与layout构建证据

本地c36d65a基础；Go1.27.4／Rust1.95.0，macOS darwin/amd64。无Windows连接、用户安装／会话、真实Agent、OS clipboard或编辑器。所有PTY和TCP来自临时HOME／config／registry的合成shell；纯内存probe没有PTY。失败不被覆盖，过渡和最终源分开。

- `shared-pool-red`：实际旧模块四份近8MiB回复已占池，新的64KiB共享画面仍能分配；明确行为RED。后续`shared-pool-first-green`是新共享类型缺PartialEq／Debug导致的整合编译失败，不能算运行验证；`shared-pool-green`首次单项GREEN。
- `shared-pool-all-green`／`shared-pool-final-tests`：先后内存harness试次，较晚21项通过；它还没加入capture模块的测试。最终公共`public-memory-harness`以prepared真实模块／parser运行24项、0skip，含capture、cache、compact与reply，不与其他轮次累加。
- `capture-guard-red`是缺新模块的编译失败，仅为新增接口RED，不能当现场／原生失败。`capture-guard-green`先3项；最终`capture-final-tests`6项包括3项共同池测试，保护不发布prefix、增长旧新同计、资源／取消释放及Unicode。
- `reply-final-tests`11项包含3项共同池测试，与公共24项有重叠，不能相加。共享文本Debug只给长度；无原文／内容hash。
- `native-memory-first`是较早共享join实现的实际PTY试次；其pool high=12,896,417B，不是最终源。最终`native-final-race`10项含子项通过、0skip：大legacy复制构建限额、命令链停止／CLI非零、原compact／shell实际输入、4视图共享及close租约归零；`construction refusal`结构行为为capacity 8,384,512／limit同值、pool high12,896,465／limit33,554,432B。不是整个backend工作集、全部临时对象或Windows峰值。
- `frozen-final.json`：最终binary 3.007秒0B／0重复帧，rows-builds36→36，关闭row cache36,728→0B、view client1→0，原shell保留且owned最终端点关闭。源／binary指纹与较早试次分开；不是稳定时长或输入延迟验收。
- `slot-cleanup-final`和`sources`是实际slot函数提取的poison剪枝，1pass／19filtered，无socket／OS剪贴板／原生panic注入。
- `go-all-final-race`及`go-all-final`是最终同源完整Go轮；计数／skip／终态详见final-checks.json，不拼接多轮。可选backend及真实Rust codec peer已设置；两个Windows限定测试仍明确skip。
- `native-final-build`／`windows-final-build`分别为native和MSVC release交叉构建；后者4m39s exit0，未执行Windows。`go-windows-build`仅Go交叉构建。`build-products.json`保存精确摘要，不代表新runtime profile、完整便携包或更新边界验收。
- `source-manifest.json`为prepare产出的122成员，逐项且完整文件集合匹配实际两平台构建源，Cargo.lock不变；`memory-harness-sources.json`固定公共harness真实模块与fixture，`local-source-sha256.json`固定Go测试／独立模块／工具／patch源。所有hash都是源码或构建证据，不是终端正文摘要。
- `source-limits-final`／`catalog-final`／`go-final-vet`／`go-final-mod-verify`为最终检查；339目录校验不执行产品或Windows测试。所有本轮作业均须确认终态才归档。

此32MiB池仍不含所有typed snapshot、组合metadata、其他临时副本／队列节点，不能据此关闭完整A2或STAB-014/018/020。v2连接／可靠事件／credit／delta、Windows8h闲置与资源／实体交互／完整包更新回退仍未完成。不推送／发布或更改用户环境。
