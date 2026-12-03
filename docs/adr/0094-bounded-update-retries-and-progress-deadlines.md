# ADR-0094：更新下载的分阶段诊断、有界 GET 退避及进度期限

2026-12-03。状态：已接受／实现；用户明确要求在 436ea22 诊断基础上修复，先报告测试，不操作安装或发布。关联 FL-016/017/018、STAB-012/016；只细化 ADR-0070 下载及 ADR-0091 调用期限，安装／备份／回退／格式合同保持。

## 证据与决定

固定 Alpha 5／main 的三个 GET 共用 `release download HTTP 502`，没有状态重试。[前轮诊断](../testing/results/2026-12-03-update-502.md)本机公网 Go 在 120 秒取得 7,598,400 字节、curl 在 120 秒取得 8,581,440 字节，均未完成 26,894,336 字节的 exe；这只是约 63–72 KB/s 的网络样本，不是现场 502 根因。按这个速率完整程序约需 6–7 分钟，旧固定两分钟会拒绝持续前进的流。

因此分开三件事：有限重试临时 HTTP 响应、可靠报告失败边界、给持续进展的正文合理但有限的时间。延长期限不被描述为修复 GitHub／代理的 502，用户网络仍未核实。

## 下载与调用预算

| 边界 | 新源代码的上限／行为 |
| --- | --- |
| 整次 Download | **10 分钟**，包含元数据、退避、清单、程序、磁盘校验／暂存；Engine 自身强制，U 与 CLI 使用同一期限／原因；更短调用者期限和取消优先 |
| metadata | **20 秒** aggregate，含最多三次尝试，仍限 256 KiB；给短请求及退避留空间，不逐次刷新整段期限 |
| manifest | **30 秒** aggregate，仍限 32 KiB／API 指定大小及摘要 |
| 每次响应头 | **30 秒**，从尝试开始计算，含连接／TLS／允许的重定向；不等同于仅发送后等待 Header |
| 正文无进度 | **30 秒**没有正字节 Read 则取消并关闭原响应；零字节成功返回不续命；EOF 结束网络 idle 区间，后续哈希仍受整次总限 |
| 发布列表查询／安装事务 | R 的短列表查询及原有离线 apply／restart 期限保持；下载成功不执行安装 |
| 下载后的安装检查 | 独立父工作台 context 下最多 **5 秒**；不复用已过期下载 context，不覆盖首个传输错误 |

10 分钟是针对现有体量和已测低速的工程预算，不是任意 64 MiB 文件的最低速度承诺。持续滴流仍受总期限终止；不以进展重置整次期限，也不无限延长 UI worker。公开 Alpha 6 及之前的旧字节仍是旧策略，须新构建才生效。

## GET 重试边界

- 只对响应头阶段收到 **502／503／504** 的安全 GET，应用层最多 **三次尝试**；等待 500 ms、1 s。每次从同一个经过验证的规范 URL 开始，重新走 GitHub 跳转，不复用短期签名 URL。
- 等待可取消，纳入阶段／整次预算。有效 Retry-After 秒数或日期取其较长等待；超过 2 秒的有限自动等待预算则直接报告本次 HTTP 失败，不提前冲击服务、不无限等待。大整数／溢出也保守停止，不转换溢出时长。
- 不自动重试 401／403／404／429、拒绝的重定向或普通 transport error。不把 Go 对特定连接错误的内部重放误称为本策略。
- 200 后的正文失败／停流立即失败并清本次临时文件，不跨响应拼接半流、不加 Range／断点恢复。下一步若要恢复正文，另定义验证器和身份合同；本轮没有盲目重放 Apply／Backup 或切换入口。

## 脱敏错误与安全合同

`DownloadError` 分别报告 metadata／manifest／program，headers／body／verify／stage，最后一个允许的 HTTP 目标主机、状态码、尝试次数和有限原因。正文出错时明确 headers 已是 HTTP 200，不再将正文读错折成清单 hash mismatch。EOF 不完整、无进度、总期限、较短调用者期限、取消与网络超时可区分，保留安全的 errors.Is 取消／期限／EOF 身份。

Error 不保存 URL、重定向 query、userinfo、代理地址、认证头、原始 transport error、服务器错误正文或原始响应头；包括 `%+v` 等格式也不恢复它们。主机仅为 api.github.com／github.com／release-assets.githubusercontent.com／objects.githubusercontent.com 或 unavailable，不标榜这个目标主机就是 502 的实际生成者。系统代理／透明网关仍是独立现场条件，不改代理或 TLS。

保留 HTTPS／三跳／允许域名、规范本仓库入口、API uploaded／size／digest、清单与程序双摘要、兼容性、原安装身份及非覆盖文件规则。先完整校验才发布 pending；网络失败不得改变当前／previous／数据，不执行候选。取消发生在完整候选已提交之后，仍遵循 ADR-0091 的迟到候选重新审阅语义，不能自动安装或当作撤销已提交结果。

## 资源与实现

每个打开的响应只用一个可重置 idle timer、一个取消关闭回调；尝试另有有限 header timer。不为每次 Read 启 goroutine／新 watchdog，不添加队列、常驻服务或日志历史。仅一个原有下载 worker，流式写入沿用 32 KiB 缓冲及 64 MiB 程序上限。自有 Transport 在响应结束释放 idle connections，错误响应不读入数据文件。

使用 Go 1.27.4 标准库独立实现，无新依赖／上游代码复制。[Client.Timeout／Transport](https://pkg.go.dev/net/http)、[context.AfterFunc](https://pkg.go.dev/context#AfterFunc) 和 [RFC 9110 Retry-After](https://www.rfc-editor.org/rfc/rfc9110#section-10.2.3)为 API／协议依据；实际以固定标准库源码与回归为准。测试使用固定 Go 的 testing/synctest 和内存 HTTP 连线，真实文件写入／哈希；没有把虚拟时间当公网测速或 Windows 实测。

## 验证与剩余范围

以公开 Engine.Download 和真实 U 命令链测试：三个阶段首个 502 自动成功、持续 502、503／504、长 Retry-After、从规范入口重新跳转、最终 CDN 主机、认证／签名／正文不泄漏、26.9 MB 持续慢流、停流、零字节伪进度、滴流总限、响应头等待、取消（含退避）、短／长流、清单／程序摘要拒绝及失败无 pending。当前程序／previous／数据均做字节不变断言；候选执行／备份／安装回调被断言不调用。

真实回环 TLS 覆盖成功／502／headers stall／body stall；本机公网在自有 Alpha 5 副本只下载／暂存，不更新用户安装。完整普通／race／vet／模块与 Windows 交叉构建分别记账，见[实际报告](../testing/results/2026-12-03-updater-resilient-downloads.md)。用户源版本、Windows 网络／代理及现场 502 尚未核实；不声明新发布、用户机修复或完整升级窗口链验收。
