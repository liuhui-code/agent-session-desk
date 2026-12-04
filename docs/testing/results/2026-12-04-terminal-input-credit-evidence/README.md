# ADR-0097 退休信用与Go发送端证据

范围见[实际报告](../2026-12-04-terminal-input-credit-client.md)。`SHA256.json`覆盖除README及清单自身外的附件；摘要对象是源码／构建／公开夹具证据，不是用户终端输入或输出。

- `credit-red/green`是实际认证服务缺少／具备退休通知的对照；`go-api-red/initial/green/ascii-control`保留API未实现、类型重名、普通shell Unicode夹具未得到结束标记及ASCII对照，不能将它们都当传输根因。
- `slow-progress-red/green`使用原Output 5ms返回延迟，证明信用就绪判定缺口及修复；不是Windows kernel Write阻塞或实体显示。
- `input-peer-suite/peer-policy-final/early-write/input-policy`是Go合成net.Pipe与实际本地准入层，30项及60＋4控制占用模型分别说明，不替代原生共同饱和／性能资源门禁。
- `all/race.jsonl.gz`为最终count=1原始结果，`before-control-model-fix-*`保留原64槽测试遍历96槽的失败；`control-model-green`保持原64断言并新增Input空槽检查。
- `source-*.json.gz`、`source-verification/native-builds/windows-products`为九角色冻结来源／产物与cross-build。普通181成员、fault182；原AUTH／Main／VT／writer未替换，正常入口未注册。
- `input-budget`与独立源码只度量编码owner收费，`input-contract/native-check`是对应真实Rust模块／队列及自有Unix PTY；两组测试共享部分模块，不相加当独立覆盖。
- `cache-eviction*`与cargo clean记录仅涉及任务专用可再生缓存，源码、证据及验证二进制副本／module缓存保留。`cleanup-audit`只检查本任务映像路径及编译器，无用户进程参数或终端内容。

本地原始目录 `/private/tmp/asd-v2-input-credit-20261204` 保留冻结源、二进制和未压缩日志。无Windows执行、真实Agent、用户剪贴板动作、自动应答、日常安装修改、推送或发布。
