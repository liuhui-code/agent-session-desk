# ADR-0097：复制取消与执行前容量拒绝

基线bf26145，保留此前updater／删除／紧凑帧／输入提交。本轮仅隔离本地候选；不连接Windows，不操作用户会话／安装／剪贴板，不推送或发布。不是完整A～D验收。

## 修改与边界

- 未发布1024能力增加`pointer-cancel`。复用原按下时的未来帧、descriptor／origin与native Main额度，只退休原binding/G的未来yank和捕获预留；无鼠标helper、PTY、Escape、yank或共享选区清理。
- Go只在press Write／applied／credit已确认后发送；原Main安装press先于该receipt，取消不能被迟到press复活。重复取消无新的wire操作；真实up与cancel共用一个未来owner。peer更改authority后取消仍能释放自己的owner，不恢复自己的旧格权限。
- UI纯取消、修饰变化、按键、paste、resize、wheel及切Tab前seal motion并排入原FIFO，切换仍读屏／ACK，等原pending／native drain再撤旧目标；新Run只接新独立输入。hard删除／断线直接撤权／close，不合成取消或松开到新Run。legacy未提供可选取消接口时保持原边界。
- native copy键／文本Context之前在Main交互层临时申请，额度失败会作为终态抛出。现在所有非release交互在执行前预留，拒绝返回`native-capacity`且未执行原键处理；开始执行后的native／提取／event失败不改成安全not-sent。

## 原始证据

临时根`/private/tmp/asd-v2-copy-cancel-20261205`，原文与指纹见[证据](2026-12-05-terminal-copy-cancel-evidence/README.md)。

| 日志 | 实际范围 |
| --- | --- |
| 01 | 新cancel常量缺失的编译RED；同时包含新增测试误用不存在结果字段，已修正测试，不算历史产品缺陷 |
| 02 | Go wire既有合同通过；新增cancel强制0/0格与原G，沿原空payload编码 |
| 03 | Go新入口＋冻结bf26145原生候选，原Main拒绝新action，精确`peer-copy-state invalid-command` RED，非Windows现场 |
| 04–06／09 | 固定ZIP＋实际107模块候选构建；66轮原生按下／拖选／取消通过，超过Source的64未来槽，不生成yank；旧up不能复用，原shell保持 |
| 07／08 | 实际Go wire＋合成peer中五类UI纯取消均RED（只有down或后继text）；接入取消FIFO后race GREEN；原legacy copy手势回归保持 |
| 10 | 同一Go wire压住原press，排入motion、切Run、旧release及新z；结果严格原Run down→drag→cancel，新Run只有独立copy:text z；旧budget归零。模型／合成peer，不是实际Windows输入 |
| 11–13 | 仅隔离fixture在真实Main Context准入前填原32MiB逻辑池；旧Rust对copy键返回`peer-copy resource-limit`并关闭，RED |
| 14–17 | 所有非release先预留Context后，同一原Main的key与text拒绝为`native-capacity`，credit返回，新checkpoint／原shell可用，GREEN。逻辑池压力不是RSS／OS内存 |
| 18／19／21 | 最终产品源码与实际native候选再构建，取消不改变共享Selection／CopyCursor／offset，peer cursor ABA后仍只退休自己的owner；原pointer／Connection／yank及UI矩阵race通过 |

Context绿色产物在16构建完成后冻结；期间启动的19使用同一Cargo target，实际等待前构建锁，后续原生主候选另行冻结。测试角色与manifest摘要单列，不能将mutable target路径当已固定二进制。21的backend包显示no tests to run，不能记作新backend原生验证。

## 门禁

- 普通227.647s／race232.425s，各3034 pass、2个Windows专用skip，1294个顶层pass；23测试包通过，4个无测试包。vet1.607s、module verify2.040s退出0。
- 门禁前后943个Go／module输入和31个冻结native角色摘要一致；107个owned Rust模块、patch与固定prepared source一致，依赖锁不变。
- 四个Go Windows目标构建通过；正常未注册Rust Windows release构建4m17s。冻结runtime 9,893,376B，SHA256 `d2e6f2e066b87d4ebbf869011f67bd775001f415bb64d52585847ae0d7ab3dae`。仅交叉构建，无Windows执行。
- 产品源码500行、catalog生成与diff检查通过。保留全部失败原日志，不把替身或交叉构建写成Windows实机通过。

## 剩余项

审查另发现本地未准入的后继输入／新press会过早丢弃Go原owner，需在下一条行为RED→GREEN修正，不能把当前取消链路称全准入验收。该子项完成原手势取消，不等于完整B：通用wheel路由、clipboard-off／external command与绑定策略、Main／parser／socket停滞和完整资源／公平性仍须继续。C自动同步、已ACK基线行delta／有限resync尚未实现；D完整portable新旧组合／回退与Windows真实输入、宿主滚动条、8小时默认shell纯闲置、Agent退出均待验。正常runtime1024／默认v2不变，未发布。
