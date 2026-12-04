# ADR-0097：原生程序事件来源与独立消费额度候选

基线`7cbfe0e`，设计补充`22951c1`。继续完整A～D目标，保留先前updater、删除、键盘／链接与传输修复；本轮不连接Windows、不操作用户安装／会话／剪贴板、不推送发布。正常runtime仍不注册v2，不公布完整base。沿固定psmux3.4.0及原MIT来源独立实现，没有复制iTerm2代码、增加依赖或改变Cargo.lock。

## 原始断点与改动

原live VT的OSC52写入先进入Screen最新槽，之后server再排空到全局最新字段；即使可靠地运输最终Screen，也不能保住此前已覆盖的意图。本轮在原解析语义点接入有界observer，先取得事件owner，再继续原legacy路径。observer属于实际QueuedPaneWriter生存期，带真实backend／pane epoch；copy快照不复制活动observer，原live parser重建继承，writer替换撤销旧订阅。无订阅不保存事件历史。

同一原认证连接在首屏ACK后显式订阅，由Main核对native身份并安装来源，真实响应写出后才发送Event。源event ID与每binding连续delivery sequence分开；四个订阅者分别有64项／256KiB信用，不经可替换view槽。payload解码先租容量、严格验证UTF8／NUL及base64，≤64KiB；JSON重新规范编码，≤96KiB且按原64KiB物理记录分片。来源／payload／编码／共享弱引用存活均有容量owner；不在业务锁内做socket或host调用，不新增每事件线程。

received仅确认接管，不释放端到端额度；consumed与原Write真实返回同时成立才退休。累计旧回执幂等，未来回执失败原binding；5s接管期限独立于pong、view与30s逻辑发送期限。源策略更新与发布串行；初次策略关闭不安装来源，后来允许可沿原binding明确重试，不用重连替代恢复。订阅和事件均不授予host动作／批准／应答权限。

完整规范见[事件schema 1](../../TERMINAL_TRANSPORT_EVENTS.md)、[ADR-0097第4.5／6.1节](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。当前只是程序OSC52来源；显式yank、Go生产消费与UI还没有接通。

## RED → GREEN与实际行为

- 原`7cbfe0e`服务对真实event_subscribe报`control-schema`；新候选收到同一原shell实际OSC52的独立Event，原PID和非导出token保持，没有调用host剪贴板。
- 冻结copy期间，一次shell输出64项Unicode意图；两个订阅者按源ID得到相同64项且各自delivery连续。slow只received，fast明确consumed，随后第65项只令slow报capacity；fast继续收取、控制响应和原shell继续可用。最初Go把真实event/capacity压成peer/refused，新增固定安全映射后GREEN；未知对端文字仍不进入日志。
- 实际原shell生成64KiB文本，经多个物理记录重组；非法padding、NUL与非UTF8不发布、不占事件序号。独立真实codec探针先复现`YQ=`半padding被接受，再拒绝该情况；合法无padding／ASCII空白来源继续兼容，在线重编码为规范base64。
- 实际source policy off／on与clear-history重建只产生新意图，不重放历史。初版enabled=false后重试报control-order；修后沿原binding重新安装，不更换shell或scope。
- future received／consumed分别撤销其原binding，另一订阅者仍pong；writer真实respawn使旧source报stale-scope，新writer取得新pane epoch、源ID从1开始。此项只重建一次性测试pane，其他用例保留原shell。
- 同一writer依次关闭／重绑六次，不耗尽四个audience槽；每binding delivery从1开始，源ID继续递增。事件未received时，持续有效pong不续5s接管期限；观察约5.05s得到event-receive-timeout，快peer与原shell保持。

最初编译缺少闭包Result错误类型注解，已修正。两次burst探针失败来自未为display-message指定私有session目标，补目标后才进入真实产品断言；不把夹具失败算产品RED。沙箱下原生启动超时、loopback PermissionDenied与获准隔离执行的结果分别归档，不改为通过。

## 额度、首因及旧门禁

实际payload／slots／pool的独立探针验证：64 owner、编码256KiB（32KiB文本每项43,996B，最多5项）、FIFO、received不释放、早consumed但Write未结束仍不释放、未来／重复回执、末owner释放回基线。它没有模拟AUTH／native成功，也不是RSS测量。

旧Shared／Notify／首因／deadline探针继续执行真实对应模块和真实event slot布局，仅RPC布局明确占位。确认晚wake保留72B租约、强引用结束后弱引用配套owner仍保留6,488B至释放、同锁首因／正常EOF／迟到工作／普通拒绝值语义，受控2s非读取loopback先撤权后原Write约2.1s返回且pool恢复。此探针不替代30s全部边界、Go事件消费或Windows；6,488B含明确占位的RPC布局，不是生产进程工作集。

## 完整检查与产物

最终冻结源码及正常、service、900ms capture、4000ms capture、5ms control、4000ms publication、input fault、native race、reader race九角色逐项构建并独立保留产物；普通源码175成员、fault176，原AUTH／Main／VT服务未被替换，测试构建只注入原认证后的注册入口。固定源ZIP仍SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。

797份Go源码／模块输入在完整检查前后逐项一致。普通与race各2682项通过、2项Windows条件skip，23包通过／4包无测试；vet、module verify、源码500行与catalog check --generated通过。两项skip仍为Windows启动环境／脚本边界及PATHEXT路径，build-tag原生Windows同样未执行；339条目录保持designed/not_run与217 ready／122 needs_decision。新程序事件的9项top-level及2项子测试均在普通／race实际执行，其中最终普通ACK期限观测5.044s。

Windows仅交叉构建：Go程序27,095,040B／SHA256 `6b2f9a523e2732e83b31b5bd2a8d41089c1a4f3b15573fad5f84c58cf5dc4dc3`；正常未注册psmux为9,753,088B／SHA256 `6a1430d9312c0a92d09d6f9abf2601120405545e4dbc3299da2c660092c16af3`。不是原生执行，也没有完整便携包／升级部署。原有两项parser通知方法缺文档等上游警告保留，构建无错误；不因此降低发布门禁。

原始失败、最终检查、九角色source manifest、源码覆盖与产物结构证据见[附件](2026-12-04-terminal-program-event-evidence/README.md)。最终私有backend可执行路径进程审计0匹配，无强制清理。不采集用户正文、输入、clipboard或其数据摘要，源码／二进制SHA仅用于复查构建。

## 完整目标仍未完成

Go严格事件schema／有界pending与真实host串行消费、UI Session/Run／删除及焦点代次、60＋4保留槽与饱和进展、显式yank／鼠标释放origin、同次Win32副作用去重、完整v2输入／whole-operation／release额度、自动推送、A2全池及行delta仍待实现／验收。当前Go生产只读入口仍拒绝Event，只有隔离测试用通用decoder接收；不能称event-v1或base已经交付。

阶段D的Windows全包／原生控制台输入／真实剪贴板、实体反馈、8小时默认shell闲置、Agent退出回原shell及资源门禁仍开放。普通Windows纯闲置与宿主滚动条现场根因未闭环，不因本轮可靠事件通过就宣称timeout／freeze已修。下一步沿原ADR接Go消费与控制额度，再完成其余基础、delta和完整runtime门禁，不缩减目标。
