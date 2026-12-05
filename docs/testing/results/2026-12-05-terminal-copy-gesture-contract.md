# ADR-0097：复制指针原手势关联与未来帧合同

基线`a9f2820`，沿4.25的1024保留能力推进；它仍不广播、不选择，Connection／UI未开放。没有Windows连接／用户会话／剪贴板操作，未推送／发布／部署；updater、删除、既有交互和预算提交保留。

## 已实现

[Go copy codec](../../../internal/terminal/wirev2/copy_command.go)及[Rust input预检](../../../tools/experiments/psmux-transport-v2/transport_input.rs)要求pointer的copy_gesture：down／drag-begin必须等于本请求，drag／up引用非零较早请求，其余copy／input禁止携带。schema不授予执行权限，后续仍要实际手势与scope检查。原CopyState／512键盘与program mouse字节合同不变。

[Go未来up帧](../../../internal/terminal/wirev2/copy_release.go)复用原4096B release owner，copy suffix与普通codec共用；真实up才填入一次，signed最终格保持。满8MiB预算无需另申请frame，错误gesture／动作／越界不会填掉空owner。不自动生成up，不做host效果。

## 实际证据

- `01`4类无gesture在旧Go仍编码的RED；`02`Go GREEN，`03`真实Rust parser缺原gesture的RED；`05`Rust全部66个串行合同通过。
- `04`Go copy／原prepaid mouse定向race10次；`08`整个wirev2 race通过；含满额、最大u64、signed边缘、重复up和坏up后合法up。
- 新鲜source-1从固定Alpha4 source zip（SHA256 536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767）准备，累计patch／102模块与lock摘要保存；native cargo check通过，另构建entry注册／512／mouse／clipboard-spy隔离副本。它没有1024执行入口。
- `10`Windows cross最初误用默认用户cache的symlink设置被sandbox拒绝；未申请或修改用户cache。核对cargo-xwin隐藏XWIN_CACHE_DIR后，改用既有自有临时cache，后续结果单列。

## 最终门禁

最终普通／race各3,004项通过、2个Windows专用skip；顶层各1,273项通过、23测试包／4无测试包。普通200.797s、race211.607s、vet1.313s、module verify1.887s，均退出0；927个Go／module输入与29个native角色环境项的文件摘要前后一致（含别名，不代表29个不同构建）。source500、catalog generated与diff检查通过。

当前源码的512／mouse／clipboard-spy隔离候选用于SESSION／CANDIDATE／COPY_INTERACTION三项环境；其余冻结f904942角色继续作兼容回归，没有把它们写成全量新runtime重建。`15`新候选定向native race通过19.044s，含原复制／Unicode／resize／旧client和90-owner。当前源码native cargo check与候选构建分别16.35s／28.67s，累计patch／Cargo.lock未改，102模块中只3项schema相关变化。

Go四个Windows amd64主程序／测试二进制交叉构建通过；Rust普通未注册v2的Windows **release**交叉构建通过3m22s，9,861,632B，SHA256 `772a934983c32631489da062e02bd030b62f4d98ec1b8b0ad746fdbd1bd6a424`。此前f904942是dev／debuginfo的16,912,384B，不能把大小差异解释成运行内存改善。没有执行Windows，没有创建或推广新的完整bundle／runtime profile。

`20／21`还将实际Go编码的7条公开合成输入（共1,598B）送入实际Rust parser，原gesture、最终signed格、Unicode及BTab逐项通过；它是codec探针，不是native pointer可用证据。完整66项Rust合同与该单项分别记录，不合并成未执行的完整67项。原始失败／构建／门禁／来源见[有界归档](2026-12-05-terminal-copy-gesture-contract-evidence/README.md)。

## 剩余

本切片只闭合关联语法和Go未来帧；native Main准入、未来原请求／事件／origin owner、共享copy状态修订／ABA、Connection和UI手势尚未完成。完整指针不得提前启用；运行时不把旧frame、Run切换或删除后的up当合法选择。policy限制、wheel、完整资源／公平性、自动同步、C行delta与D Windows仍继续，未宣称现场freeze已修。
