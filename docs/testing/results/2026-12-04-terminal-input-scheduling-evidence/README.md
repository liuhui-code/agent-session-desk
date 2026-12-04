# 输入Main调度局部证据

对应[报告](../2026-12-04-terminal-input-scheduling.md)和ADR-0097第4.14节，基线bb1ac98。全部数据来自隔离合成夹具，不含用户会话、原始输入、表单、剪贴板或终端正文。公开测试常量／源码／产物可取构建摘要，不对用户终端数据取摘要。

- `fast-mode-handoff-red`：真实原AUTH／Main／worker在query早完成、Preparing Box晚150ms交接时，原Go API3s超时的RED。
- `view-input-dispatch-red`：旧writer在完整view最后Write未返回时阻止Main派发，原pane公开reader500ms内未收到输入。900ms注入是**完整字节之后的返回停滞**，不是Windows／ConPTY／真实网络慢写。
- `targeted-green`／`stalled-receipt-green`：新的真实Main／PTY单次递送、早基线拒绝、原shell身份；native见字节与900ms回执或4s停滞后的3s本地uncertain分别记录，不授权输入重放。完整ordinary／race又独立执行，不累加为更多类别覆盖。
- `native-cause-red`：Ticket getter尚未实现的编译RED，不称运行复现；`native-green`的85项原queue／native fence／budget／policy／owned PTY含新pipe首因→query→close合同。不是实际Win32 API、进程身份或全局console锁公平性证据。
- `pending-order-red`：原poll方法按复用slot顺序取得较晚错误的真实算法RED；`pending-order-final`的两项及`dispatch-final`的四项抽取原方法／选择器，以惰性Pending或descriptor布局检查次序／所有权。无AUTH、Main、native API或OS调度，不能替代真实服务回归。早期GREEN／含布局可见性警告的首版dispatch探针也保留，不混充最终无警告结果。
- `deadlines-green`／`wake-green`：原Socket／State／Notify／pool、明确占位的RPC与input布局。验证原物理期限、慢sink撤权先于Write返回、计时阶段退休及两个等待者；不验证新dispatcher输入或生产State完整尺寸。
- `input-contract`：51项实际schema／assembly／ledger合同，固定registry依赖逐项核对；与85项有共享模块，不相加。
- `native-builds`及`verified-*`：14最终角色的源码／日志／二进制摘要。正常源保持v2不注册，测试副本只在原AUTH后注册；fixture对原Main／worker／Write返回点加有界等待，不替换真实控制／VT实现。`green-*`和旧RED来源分开。
- `all`／`race`／`go-checks`：最终冻结源码的两个完整Go执行；相同测试分别统计，不合并。两个Windows PATH/PATHEXT条件skip不算Windows执行；vet和模块校验单列。
- `go-inputs-*`／`source-verification`：仓库Go源码／模块输入冻结与20份prepared树、80模块指纹；包含归档参考源，不等于产品编译单元数。
- `windows-products`／`windows-*-build`：ASD与正常未注册v2的psmux仅交叉构建，未执行／安装／整包升级或回退。普通Windows默认shell长闲置、Agent、IME、鼠标和最右侧宿主滚动条仍待验。

文本／JSONL及harness材料gzip原样保存；`archive-verification.json`逐份记录解压后与临时原件一致。`SHA256.json`覆盖所有归档文件（不含自身）。源依固定ZIP、累计patch及模块重建，原MIT notice保留，依赖锁不变。无新发布依赖，不复制iTerm2代码。最终任务审计只匹配本轮隔离映像／编译器路径，不操作用户进程；pool回基线不等于整个进程RSS归零。
