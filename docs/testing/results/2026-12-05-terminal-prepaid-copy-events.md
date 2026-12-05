# ADR-0097：未来复制事件额度与原池转交

基线`f5cdfa0`。1024及生产base关闭，真实press／Main／UI尚未生成该owner。本轮只改owned Rust与组件探针，Go产品保持；不连接Windows或操作用户会话／剪贴板，不推送／发布／部署，保留updater／删除等提交。

## 实现

- [原池租约](../../../tools/experiments/psmux-transport-v2/transport_memory.rs)分拆无release／reclaim空窗；预付文本与frame移交不可变owner，无额外quota申请。错误adopt先释放实际data，再退休原owner；多余容量可在对象报价内归还。
- [事件队列](../../../tools/experiments/psmux-transport-v2/event_slots.rs)的一个未来owner计入原64项／256KiB，尚未发布不花序号；不可clone的Arc对象身份防止同整数跨队列代用。Drop仅原子取消，避免在原State锁内清理时重入。
- [Source预留](../../../tools/experiments/psmux-transport-v2/event_future.rs)绑定原scope／订阅与真实后继request，只在实际publish生成user_yank。文本与未来frame在press之前付费；不广播、不调用OS clipboard。空release不制造事件，撤销后拒绝发布。
- [编码](../../../tools/experiments/psmux-transport-v2/event_payload.rs)共用规范writer；预付路径有精确容量与selector／source边界校验。原[事件writer](../../../tools/experiments/psmux-transport-v2/event_send.rs)接管一次frame owner并保持至实际Write结束。普通程序／键盘来源语义和限额保留。

## 组件证据

`/private/tmp/asd-v2-prepaid-transfer-20261205`为自有临时目录；原始条目待最终门禁后归档。

- 01／04／10／14是新API尚不存在的编译RED，不称历史缺陷；03／06为6项分拆与8项文本合同GREEN。
- 12保留测试最初误认为action是128KiB的失败；实际既有限额96KiB，改正fixture为原上限，未增产品限额。18保留切换opaque token后的一个测试旧整数签名编译失败，随后修正。
- 16为29项原模块GREEN；20加入锁内取消与跨队列owner后30项GREEN。
- 25在复用生产transition的Source组件探针复现：press前future capacity错误成为终止Err；改为结果值后27／31的34项通过。该探针使用实际Source／future／slots／codec／pool和从生产文件提取的transition，**Shared外壳、wake与VT trait是显式scaffold**；没有实际parser、socket、Native Main或host调用，不能算原生端到端。
- 32原事件FIFO／64项与256KiB／early ACK／原Write合同探针通过；23／33实际psmux cargo check通过，后者16.55s。
- 独立分配探针只用公开合成字符串，空／ASCII／Unicode报价分别72／78／89B，观察到同样的1／2／2次分配。不是RSS／Windows计量。

## 最终门禁

- 104个owned Rust模块，8个新增／变化；固定源码archive SHA256为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。累计candidate.patch和Cargo.lock相对f5cdfa0未变。
- 35当前候选原生构建35.29s；37使用该冻结候选跑事件／复制／宿主交接／90 owner饱和的Go race子集，52个顶层测试通过，23.848s。它验证原有原生路径兼容，不能算未来gesture已经接入。
- 36 Windows normal／未注册v2 release交叉构建4m09s，9,861,120B，SHA256 `13d7176612d4a85d9e14be0064043be2da68fd9ac298bfc0b73580aab684fed9`；不是Windows执行或portable全包验收。
- 43完整Go普通／race各3,004 pass、2 Windows条件skip（顶层1,273 pass），分别199.352／207.042s；vet 1.349s、mod verify 2.054s通过。927个Go/module输入与29个native环境角色前后指纹相同；Go源码相对f5cdfa0没有改动，三个候选角色使用本轮runtime，其余角色复用此前冻结构建，角色数不代表独立构建数。
- 产品500行、catalog generated及diff检查通过。最终手工复核曾误用catalog的`--check`选项，被CLI拒绝；44改用既有`check --generated`通过，没有放宽检查。

原始日志、公开合成probe与源码清单见[证据目录](2026-12-05-terminal-prepaid-copy-events-evidence/README.md)。

## 剩余

Source API目前没有由真实press调用。native临时提取与Main预留、共享copy变化／ABA撤权、Go未来origin与gesture、Connection／UI、wheel、完整资源／公平性和C／D继续。不得据此启用1024或宣称Windows实体拖选／纯闲置freeze已修。
