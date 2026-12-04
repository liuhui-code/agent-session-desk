# ADR-0097：后端绝对期限与完整结果接管候选

基线`3bfb17d`／`bd8695b`，继续完整A～D目标。上一轮仅完善设计；本轮接着保留的未提交后端候选，落实ADR-0097第7.4节。不连接Windows、不使用用户会话／安装／剪贴板、不推送发布。正常runtime仍不注册PERSISTENT v2或公布完整base；不是现场freeze修复或完整v2验收。

## 已证实的问题与修改

旧候选`write_loop`在control不为空时continue，ACK到期检查位于空队列分支。实际认证服务、同一原shell上，每次仅一个未回应ping、在原control记录完整写出后注入5ms停顿，使下一条合法ping在writer继续前到达；不ACK首屏。旧版超过6.5s仍未终止，RED记录保留；不是请求洪泛、Windows实体复现或PTY静默根因。

现采用原reader／唯一writer加一个固定监督任务，不按消息创建任务。监督按State中的capture／ACK／不可延长view到期点检查，短锁内锁存首因并撤权，锁外通知原client关闭。writer不再在空队列处重做可过期的阶段判断；控制回应不能给view／ACK续期，原socket Write阻塞也不阻止监督撤权。正常ACK后的idle没有screen deadline。

**完整结果接管才算完成捕获。** Cell保存元数据在`send_shared`之前，只看Cell就绪会留下未完成handoff的盲区。writer和监督在同一短锁下非阻塞读取真实Reply通道，完整Reply与Info接管到唯一Pending.ready owner后才退休捕获期限。原租约跟随Reply转移，没有额外整帧复制；原生错误沿同一结果通道保留，不用超时遮盖。元数据已就绪但实际结果未转移仍受3s期限限制。

view发送的不可延长截止点也约束插入的小control写；**不把可被合法ACK撤销的旧期限塞进正在执行的Write**。所有协议字节仍由唯一writer写出；到期先撤权，当前有界记录／最终错误写出和shutdown随后完成。半记录错误不得追加另一条错误记录或结束符。初版尝试从监督线程shutdown Read，实际测试失去末条typed原因，已撤掉；该失败独立保留，不称错误必达。对端只见EOF时仍只能陈述本地读取证据。

Notify改唤醒全部相关waiter，并保留generation检查防丢通知。writer启动失败撤销已启动监督并join；正常退出也等待固定任务结束。监督请求256KiB栈；这不是测得的OS工作集成本，也不宣称全局32MiB／资源预算已闭合。活动进程／原shell不因该View失败退出。

## 定向证据与边界

仅公开合成数据、隔离Unix backend／原`/bin/sh`和loopback；具体日志／manifest见[证据目录](2026-12-04-terminal-backend-deadline-evidence/README.md)。

| 检查 | 实际结果 | 证明范围 |
| --- | --- | --- |
| 持续单个在途ping、不ACK | 旧版超过6.5s RED；当前约5.001s报consumer-stalled，808个关联pong | 原AUTH／服务／记录；健康peer仍能Probe和捕获且native scope不变，原shell PID／非导出token及后续legacy输入保留 |
| 实际Main捕获等待4000ms | 约3.046s报producer-timeout，仍收到30个pong | Main不替换；迟到请求不能恢复旧View，Main返回后原shell仍可输入 |
| Main900ms正常捕获 | pong约0.193ms，checkpoint_result约906.7ms | 控制不等Main；是单样本，不是p95或Windows反馈 |
| ACK后的正常idle | 6s无输出后仍能原scope捕获，关闭View后原shell仍保留PID／非导出状态及输入 | 短Unix软件合同，不替代Windows 8小时或真实Agent |
| 元数据有但完整结果无 | 真实publication-delay 4000ms，约3.054s报producer-timeout，30个pong，原shell仍可输入 | 仅绑定后注入，不把Cell就绪提升为结果消费 |
| ACK退休、native错误、双waiter与清理 | 实际state/watch/Cell方法＋明确RPC／Reply布局占位的探针通过 | 退休旧timer、原错误保留、notify_all及有界owner归还；不是原RPC或VT运行 |
| 阻塞Output与独立撤权 | 实际loopback Socket／Output在约66条control后阻塞；撤权先于原Write返回，总计约2.102s返回 | 使用受控2s不可延长写预算；不是完整30s view／所有5s无进展门禁或系统剪贴板 |
| 已过期view不写入 | 原Output拒绝，peer无字节，下一合法记录ID仍1 | 无部分前缀、无序号消耗；没有native／认证替身声明 |

保留探针失败：初次用`#{pane_pid}`取得0，只是固定Unix格式字段假设不成立，后用原shell保存`$$`及非导出token核验；默认沙箱不允许loopback的失败单列，获准仅本机loopback后执行。一次gofmt未先加载固定工具链未执行成功，随后加载原固定环境并重新格式化。首轮全量因publication夹具误暂停首次绑定而2667 pass／1 fail／2 skip；补`!r.first`限定，只重建该夹具后定向通过，并重新执行完整普通／race。均不作为产品RED，失败不删除。原生RED只指持续control越过ACK期限的行为；最终同一Go回归在保存的旧后端再次RED，当前候选普通／race均GREEN。

## 构建、完整回归与剩余门禁

固定psmux3.4.0／Alpha6源ZIP SHA256仍`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock未改，无新依赖。正常／service／900ms capture／4000ms capture／5ms control／4000ms publication／input fault七种角色都从最后冻结的handoff源分别构建，每次确认构建终态、复制后才clean同包；首次监督迭代与最终结果通道版本分开归档，不混用其产物。

最终792份Go源码／模块输入前后摘要一致；普通与race各2668项通过、2项Windows条件skip，23个包通过／4个包无测试。两项skip为`TestWindowsLaunchEnvironmentAndScriptBoundary`、`TestWindowsCommandPATHEXTOrderAndMissingPATH`，Windows build-tag原生用例也未执行。vet、go mod verify、源码500行检查及catalog `check --generated`通过；TC-TRM-021只补设计步骤，339条目录仍217 ready／122 needs_decision，不回填执行状态。既有updater／删除／键盘／Markdown／桌宠回归包含在Go套件中，不能升级为真实Agent验证。

本轮Go Windows主程序交叉构建27,037,696 B，SHA256 `370d96135074d3fbe31f5f61f653461ae9f8ad59acb336428e75054d25c0c8e0`；Rust正常未注册runtime交叉构建9,700,352 B，SHA256 `003ada2f8ce1e8d7715755192eb1efe78cf7175cee913346ac5eed6d28cd7fbb`。Unix七角色源码清单分别170成员，故障角色171；产物大小／摘要／版本沿`verified-native-products.json`。不是完整Windows便携包、Windows测试注册fixture运行或用户安装验证。所有独立Rust模块／探针也不超过500物理行；Windows依赖Crypto feature与先前相同，没有新增依赖或迁移。

119份结构归档共882,727 B，大小／SHA及gzip完整性独立核对通过；无敏感URL签名／认证模式命中。清单不含自身和README。中间监督迭代、失败首bind夹具与最终七角色分别保留；最后发布副本使用`handoff-publish-fixed`，没有覆盖旧二进制或把中间产物冒充最终版本。

仍须完成可靠event与端到端消费credit、v2 input／whole-operation／release与Win32／异步native结果、生产推送／UI及本地代次、off-focus与共享copy、A2全池／公平性、行delta及完整Windows runtime／8小时／30分钟资源门禁。跨writer／supervisor同时观察不同失败的首因竞争、任务启动失败、完整30s发送及全部慢sink边界尚需实际故障注入，不能被单元状态／2s探针替代。Windows默认shell纯闲置、Agent退出和宿主滚动条共同迟缓的现场根因仍开放；未操作用户环境或切换默认runtime。

最终只读进程审计：本轮隔离后端二进制路径匹配0个进程，无强制清理；只证明所列自有路径，不推断用户环境状态。

后续[终态提交记录](2026-12-04-terminal-endpoint-first-cause.md)已对两项真实reader／writer／supervisor交接覆盖分别RED→GREEN；这是后续源码证据，不回填本报告基线。其他输入／事件／额度、完整发送／启动失败、Windows和资源门禁继续开放。
