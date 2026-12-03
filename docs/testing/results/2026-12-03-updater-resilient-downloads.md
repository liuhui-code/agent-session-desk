# updater：有限退避、脱敏阶段与进度期限修复

2026-12-03。基线为 `436ea22` 的纯诊断，原记录保持。用户报告手动重试仍失败并授权直接实施；本轮只修改源码、测试与文档，未改用户安装、代理／TLS 设置、数据或会话，未推送或发布。现有公开 Alpha 6 原包没有本修复。决定见 [ADR-0094](../../adr/0094-bounded-update-retries-and-progress-deadlines.md)。

实现固定本地提交 **`5ae9e3bf16f346de1a04872fa5b908e1e53c9fb3`**，分支 fix/updater-bounded-downloads，包含 436ea22 祖先；后续只追加构建／报告文档，不修改该实现字节。

## 修改与安全边界

- metadata／manifest／program 分阶段，headers／body／verify／stage 分边界；错误仅含允许的最终 HTTP 目标主机、状态、尝试及固定原因。HTTP 200 后正文停流／EOF 不再混成 header 失败或单纯清单 hash mismatch。取消和期限保留安全 errors.Is 身份。
- 502／503／504 的 GET 最多三次、退避 500 ms／1 s；重新从原规范 URL 走跳转，不重用 CDN 短期签名。Retry-After 的有效等待不提前；超过 2 秒自动等待预算或大整数溢出就停止，不无限等。取消／总限包括退避；不重放安装事务，不自动续接半正文。
- 旧两分钟改成总限 10 分钟；metadata 20 秒、manifest 30 秒 aggregate，单次响应头 30 秒、正文 30 秒无正字节进度则取消并关闭。零字节 Read 不算进展，滴流仍受总限；较短上层期限优先。32 KiB 缓冲、64 MiB／32 KiB／256 KiB、规范入口／允许域／三跳／双摘要与格式约束保持。
- U、CLI 与 Engine 使用同一下载期限；apply／restart 及 R 的短查询期限保持。下载后的安装 Inspect 用独立最多五秒的工作台父 context，不再复用过期／取消的传输 context；双重失败时保留原始传输诊断。
- 每响应一个 idle timer／取消关闭回调，不为每个 Read 启 goroutine 或新 watchdog；只保留既有单下载 worker，失败只清本次自有临时文件。没有 Range、镜像、持久日志、自动答复、额外 daemon 或安装重试。

原始网络 error／URL／代理／认证／响应正文不进入 DownloadError，也不经 Unwrap 恢复。允许的目标 host 不代表确认谁生成了 502；正文 HTTP 200 也不等于完整下载成功。失败／取消测试逐字节核对当前 executable、previous、alpha.json、runtime 和受控数据，断言无 pending／intent 和暂存残留、Probe／Backup／Offline 回调不被调用。完成发布 pending 之后才到达的取消，仍按 ADR-0091 重新审阅，不能自动撤销或安装。

## RED → GREEN 与复现质量

证据位于[目录](2026-12-03-updater-resilient-downloads-evidence/)，复验不累计成独立用例通过数。

| 行为 | 有效 RED | GREEN／结论 |
| --- | --- | --- |
| 三阶段首个 502 自动恢复 | retry-red-corrected.txt，旧行为均立即失败 | retry-green.txt：各阶段成功，规范入口各两次，CDN 跳转重新获取，旧版／前版／数据保持，仅暂存 |
| 26,894,336 字节持续慢流 | 固定 436ea22 源码＋默认 HTTP Transport 内存连线，在虚拟 **2m0s** 失败，progress-wire-red-cleanup.txt | 新代码虚拟 **6m50.5s** 完整写入／哈希，stage 只发布候选；真实字节与磁盘操作，不把虚拟时间当网络速度 |
| U 外层仍两分钟／Inspect 遮蔽错误 | ui-budget-red.txt 两项失败 | ui-budget-green.txt 及最终普通／race 全过，短期 Inspect 不覆盖传输失败 |
| 超长流失去大小诊断 | size-diagnostic-red.txt，原先仅 staging rejected | size-diagnostic-green.txt，保留 program／verify／HTTP 200 的有界大小错误 |
| Retry-After 大整数被当无效而提前重试 | retry-after-overflow-red.txt | retry-after-overflow-green.txt，大等待保守终止，无 duration 溢出 |

首轮 retry 夹具错误地把 manifest CDN 响应路由成 program，修正后才认可 corrected RED。初版慢流夹具提供自定义 HTTP Client 的零 Timeout，无法检测默认两分钟，虽然通过但**不是有效 RED**；改为 Clone DefaultTransport 的内存 HTTP 连线。第一次旧源 RED 在预期两分钟错误后还暴露测试服务协程清理遗漏，保留原 panic 日志；加入 WaitGroup 后重跑只保留预期超时失败。生产没有因此改成不校验 TLS；虚拟连线仅模拟已建立连接，真实 TLS 另测。

### 控制矩阵

- 首个 502 后自动成功、持续 502 恰三次；503／504 可恢复；401／403／404／429 不重试；长 Retry-After 不越过预算；固定退避时刻 0／0.5／1.5 秒。
- 真实回环 TCP/TLS：规范 GitHub host → 302 → CDN，首个 502 恢复、持续 502、headers stall、body stall；证书只在测试信任库中固定，生产 TLS 未改。最终主机正确为 release-assets.githubusercontent.com；不输出签名／密码／正文。
- 虚拟时间：停流 30 秒、零字节伪进度 30 秒终止；取消一秒、退避取消 100 ms 退出，不再请求；有字节滴流也被缩短测试总限终止；headers 30 秒退出。关闭会解除正在阻塞的 Read，synctest 同时检查协程收尾。
- checksum 清单／程序分别拒绝，短流 unexpected EOF 与超长流区分；body error 在三个阶段均脱敏；`%s/%+v/%#v` 不恢复原 URL、代理或错误正文。当前／previous／数据与安装入口不变，失败无 pending；成功只暂存。

## 最终本地门禁

最终普通和 race 各 **928 顶层／2179 含子测试 pass，2 顶层 skip**，无 fail；两项为非 Windows 平台的 TestWindowsLaunchEnvironmentAndScriptBoundary／TestWindowsCommandPATHEXTOrderAndMissingPATH，精确回执见 final-test-counts.json，不能称零跳过。go vet、go mod verify、source 500 行、catalog 均通过。TC-REL-005 只扩充下载失败设计步骤与 ADR 引用，仍是 needs_decision／not_run，339 项完整发布设计基线不提升。生产文件与 API 实现指纹见 implementation-source.json。

完整 ordinary／race 的生命周期与关键下载诊断投影保存在 final-*-events.jsonl；完整原 JSONL 位于 `/private/tmp/asd-updater-fix-20261203/`，摘要与大小见 raw-log-index.json，投影不冒充原字节。定向 updater race 原日志单独保留。没有为纯文档重复全套测试；最终实现变更后已完整复验。

### 真实公网隔离暂存

最终产品源指纹与 public-source-hashes.json 完全相同。在本机 macOS、无 GitHub 认证、真实公开规范入口，复制已核对 SHA256 的 Alpha 5 程序／runtime 到自有临时根目录；previous.exe 为同一公开程序的额外受控副本，数据仅一个 canary，不是用户数据库或真实升级回退。

最终完整下载 **26,894,336 字节**，约 **15.57 秒**；候选 SHA256 `a7f5cdc31d79e520d4ff9f9d2447d5f56969e64580f289cd8f7f6a37be3d4941`，清单／API／产品双校验通过。Status current=asd.exe、previous=previous.exe、pending=true、repair_required=false，原有文件摘要全部相同；未执行 Windows 候选、备份或 apply。详见 public-pipeline.json/txt 与探针源 public_pipeline_test.go.txt。

前一实现快照（只差随后补充的 Retry-After 溢出保护）同样暂存成功，约 28.80 秒，单独保存。**网速与前轮 120 秒部分流明显不同**，这不是公平 A/B，也没有在公网重现现场 502；不可把速度改善归因于本代码。有效因果证据来自旧／新固定代码同一受控慢流和 502 矩阵。公网测试只证明本次最终新链真实取包并校验可用。

### Windows 构建与剩余范围

已从本地干净实现提交 5ae9e3b 完成 Windows amd64／CGO=0 程序、updater／UI／CLI 测试 exe 交叉编译；`go version -m` 为准确 revision、vcs.modified=false，记录于 windows-build.json／windows-build-info.txt。程序大小 26,949,632 字节、SHA256 `e3f9655b1e4bae4e0fd9747fea1aaef83a763845cad0a88c450495e5627ff7da`，产物仅在 `/private/tmp/asd-updater-fix-20261203/`，没有上传／替换公开 exe。

交叉编译不是 Windows 原生执行。本轮没有推送分支触发 CI 或连接用户 Windows，也没有验证其系统代理／TLS／IOCP／实际更新窗口链。用户实际源版本与网络条件仍未知，现场 502 的生成节点不能由本轮倒推出；STAB-012/016 保留现场验收项。

本轮无版本号提升、Release／tag／资产替换或用户安装更新；公开 Alpha 6 的旧 exe 不会自动获得此修复。源码保留 436ea22 的诊断祖先。
