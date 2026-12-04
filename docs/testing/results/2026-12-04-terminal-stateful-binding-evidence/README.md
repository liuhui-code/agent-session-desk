# Stateful绑定服务：结构证据

基线`61114ab`，macOS darwin/amd64，Go1.27.4／Rust1.95.0／cargo-xwin0.23.0。仅测试自有backend／Unix shell／net.Pipe和公开合成VT；无Windows连接、用户会话／安装、系统剪贴板或原始用户终端数据。源码／构建SHA不是终端内容hash。

- `entry-red`是测试常量名误用的编译失败；`entry-red-runtime`才是旧固定正常runtime拒绝stateful入口的真实RED。
- `bind-green`原认证／实际Main／同捕获native首屏；`checkpoint-red/green`在ACK后同连接第二checkpoint的RED→GREEN，数据由独立legacy路径写自有shell。
- `go-api-red/green`为Go只读连接API的首个接口编译RED及实际互通GREEN；没有把它当输入／完整base实现。
- `admission-red`第五View在文本／binary切换前丢失resource分类，修复后正常完整文本拒绝；`null-field-red-frozen`固定源码复验禁止null被当缺省的真正RED。第一次null启动期间有不相关Go编辑，原日志保留但不当冻结证据。
- `stale-source-red/green`实际自有respawn的旧native scope拒绝从未知字段变为安全静态stale-scope，新绑定pane epoch变、backend不变。
- `cancel-last-byte-red`实际通过：小样本被后续deadline先发现取消，不能作为行为RED；`cancel-last-body-red/green`使用大于预读buffer的合法合成combining run，在最后body Read取消，复现并修复错误交付成功绑定。
- `service-expanded`覆盖mixed legacy largest、坏目标无resize、credit、6s已消费idle、原PID／非export状态及关闭后shell继续；输入只用legacy对照。`framing-native-green`真实TCP半header明确24/3，AUTH／selector／bind同packet预读不丢。最终完整ordinary／race另重新执行。
- `shared-target-cache-probe`揭示共享Cargo target切换normal/fixture后命令成功但产物相同且未注册；`cache-product-check`保存摘要对照。隔离target与任务自有package清理后，实际fixture才通过。未定性为Cargo通用缺陷，不以exit0当入口证据。
- `final-native-normal/service/fault-build`分别为正常、仅注册服务的测试包、仅单次输入错误注入的测试包。正常query／强行selector拒绝与fixture实际bind两条测试均须通过；两种fixture绝不作runtime交付。
- `wire-tests`9项，`memory-final`82项，`native-final`56项（包括实际Unix PTY），集合重叠不能相加；记录/结构分配证据不是Windows渲染延迟。`control-codec-green`136B/op仅证明control阶段拒绝不允许的kind时不分配payload。
- `final-windows-build`为最终正常psmux bin的独立target MSVC cross-build；Go Windows首次链接因本机空间不足失败，保留`go-windows-build-no-space`；仅清理已停用任务缓存后`go-windows-build-final`通过。vet／mod verify此前已通过，没有降低门禁或改用户安装。
- `final-source-manifest`166成员，service fixture仍166成员但仅connection注册差异，input fault167成员；Cargo.lock保持。`source-frozen`848个源码／构建输入用于完整检查前后核对。产物版本／大小／SHA另列，动态loopback端口脱敏；日志gzip mtime=0，最终大小／摘要清单不包含本README和自身。

最终普通Go／race各2643项通过、2项Windows条件跳过，23包通过、4包无测试；未执行Windows build-tag用例。83份归档共625,751字节，经`evidence-manifest.json`逐项复核无差异；敏感URL／认证模式检查无命中。源码／目录门禁通过，目录339项仍保留设计执行基线。

复现沿[实验README](../../../../tools/experiments/psmux-transport-v2/README.md)：正常与service使用独立target，私有fixture目录必须新建；启用Go所有既有wire／JSON／view／handshake／兼容peer及正常／service／input-fault后端。memory/native固定单线程，native仅操作自有Unix PTY。

生产v2入口／完整base、input/event/health／整体credit与公平性、自动推送、off-focus copy、UI代次、delta及Windows8h／实体／资源门禁仍不在通过范围；详见[报告](../2026-12-04-terminal-stateful-binding-service.md)。不推送发布、不改变用户安装。
