# ADR-0097：终态提交与 reader／writer／supervisor 首因交接

基线`f84890d`。上一轮完成独立期限局部候选，但已保留跨observer首因竞争门禁；本轮继续原A～D目标。仅自有Unix后端／公开合成shell与loopback，不连接Windows，不操作用户会话／安装／剪贴板，不推送发布。正常入口仍不注册v2或公布完整base。

## 两个可执行RED与最小修复

| 路径 | 原实现／RED | 修复与逐步GREEN |
| --- | --- | --- |
| writer取得真实native拒绝，尚未外层finish | 在私有pane重建writer生命周期，原Main返回`identity/stale-scope`；受控交接后，原拒绝被`endpoint/producer-ended`覆盖 | 同一State锁中接管结果并提交终态，保留stale-scope；故意替换后的自有shell PID／非导出token与后续legacy输入保持 |
| reader拒绝错误binding，尚未外层finish | 原Main真实capture等待4000ms，reader先收到格式合法但外来的binding；外层完成交接延迟后，原拒绝被`producer-timeout`覆盖 | 协议校验／状态转换在同一临界区提交，保留固定解析器原分类`control-order`；原shell身份／非导出token及后续输入保持 |

真实AUTH、Main、VT、scope检查及结果通道都没有替换。测试工具只在固定原线程交接点注入有界调度等待：finish 0..1000ms，watch poll 0..1000ms；第一组900／300ms，第二组另加Main4000ms并用1000／100ms。它扩大实际代码的竞争窗口，不是Windows现场复现、用户操作延迟或任务卡死证明。

`Shared.transition`将内存操作返回的终止错误和closed在释放同一状态锁前发布，原Reply owner／租约仍转移而不复制payload。后续EOF／超时／通道关闭只能观察原终态，不能覆盖它；关闭后的closure不执行。非终止请求拒绝作为结果值返回，此次没有新增键位／输入能力或把所有参数错误变成断线。

reader锁外I/O结果在返回边界发布；reader／writer外层先finish再做native close。supervisor复用相同入口，不再另写终态字段。writer在派发待处理descriptor、新物理view片段和结束发送阶段前重查终态；已准入Write可能有界迟到，仍由原writer完成／失败，不能当作取消、资源已释放或对端必然收到原因。协议字节、上限、身份、旧runtime回退、updater和删除合同均未改变。

仲裁只承诺首个状态锁提交结果，不承诺不同线程尚未观察的错误按物理时间排序。旧legacy slot、native输入首因及未来输入／事件仍有独立范围；本修补不是全局事件可靠性或完整协议已完成。

## 状态及期限回归

实际Shared/state/watch/IO/Cell方法的隔离探针，RPC／Reply布局明确为占位：

- 一个状态操作已持锁观察拒绝，另一个线程等待正常EOF提交；原拒绝获胜，之后成功工作不执行。
- 正常EOF先提交，后来的错误不能凭空补成失败；旧binding不重新开放。
- 普通请求拒绝以结果值返回，下一请求仍可执行；仅验证内部合同，不宣称真实新键类已接入。
- 原ACK退休、capture完整结果、双waiter唤醒与有界loopback继续复验；非读取sink下先撤权，再约2.1s完成原Write，pool回到基线，不当作30s全边界或OS工作集。

初次reader回归错把合法外来binding的分类预期为`control-binding`；固定解析器实际为`control-order`，前者只用于身份编码无效。已按固定源码纠正预期，在旧／新候选重新RED／GREEN，没有改产品分类。旧期限探针又把正常关闭后的close回调计数当成健康判据；改为关闭前不得超时／撤权、关闭后不得凭空有失败，保留真正的ACK／capture断言。原失败和最终回归分开保存。

## 冻结、构建和完整验证

793份Go源码／模块输入在完整检查前后摘要相同，普通／race各2670项通过、2项Windows条件skip，23包通过／4包无测试；vet、模块校验、源码500行和catalog `check --generated`通过。Windows条件skip仍是启动环境／脚本边界、PATHEXT顺序，build-tag原生用例同样未执行。TC-TRM-021补设计，不改339条目录的designed/not_run及217 ready／122 needs_decision状态。完整Go通过不等于Rust全路径或Windows验证。

最终源码与各阶段候选分别冻结，正常、service、900ms capture、4000ms capture、5ms control、4000ms publication、input fault及两种首因交接九角色产物分开；先复制产物，再clean同包。正常及普通fixture源码170成员，input fault171，逐项重算一致；初次capture／reader迭代的source manifest和两份源码覆盖另外保存，不把它们与最终组合混用。固定psmux3.4.0源ZIP SHA256仍`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock／依赖和runtime profile不变。

Windows仅Go主程序与正常未注册Rust runtime交叉构建；没有Windows执行、完整便携包、真实Agent或实体Terminal反馈。首因回归故意重建的只是隔离自有pane；其他用例保留其原shell，未触碰用户历史／文件。只记录结构元数据及源码／产物摘要，不记录终端正文／输入／clipboard或用户内容摘要。

Go Windows产物27,037,696 B／SHA256 `0c8cd2238dd71abad737012e5276ebfffd54d28ef3790d7a3b9f6f37f584324a`；Rust正常runtime 9,700,352 B／`fec8dbdba37805ff335669d7a2e22841c91361fae95c0c1ae03ce3ebd9b57b21`。只读进程审计：本轮隔离二进制路径匹配0个，无强制清理，不推断用户环境状态。因构建临时空间紧张，仅在确认旧隔离目录无编译器后清理可重建incremental／rlib／rmeta／o缓存，保留所有源码、可执行产物与证据；当前构建没有中断或忽略失败。

[证据目录](2026-12-04-terminal-endpoint-first-cause-evidence/README.md)99份归档共672,831 B，大小／SHA及gzip完整性独立核对通过，敏感签名／认证模式无命中；清单不含自身和README。两个真实RED、逐步GREEN、错误测试预期、最终全量和构建分别保存，没有删失败或把probe占位布局当native证据。

可靠event／端到端credit、v2输入／whole-operation／release／Win32及异步native、实际推送／UI代次、off-focus／共享copy、A2全池、行delta、任务启动失败／完整慢sink、Windows全包／8小时闲置／资源仍未完成。Windows纯闲置、Agent退出和宿主滚动条现场根因继续开放，不因本轮首因精确化就称freeze已修。
