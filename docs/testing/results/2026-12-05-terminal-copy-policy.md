# ADR-0097：本地复制与宿主投递策略

基线d61e7cd4，保留此前全部本地提交。本轮Windows离线，不操作用户会话／安装／剪贴板，不推送或发布。仍为显式候选，不是完整传输交付。

## 修改

`set-clipboard off`原先连copy导航／search和手势都拒绝。现在原Main复用原引擎保留这些本地动作和volatile paste buffer，Context抑制所有同次legacy系统clipboard／OSC52／外部出口，返回yank=0；不为off按下取得native未来事件额度，也不在up临时补发。原release／Main／提取及Go未来帧仍先付费。

Go只在原订阅Write和合法false回复均完整结束后记录disabled观察；已注册可观察host consumer和Session/Run／本地／删除代次仍逐次核对。缺少host consumer或未完成订阅不能冒充off。on而未订阅仍拒绝；关闭和新binding清掉旧观察。

策略变更递增原native copy authority。旧候选在off→on后，即使同选区＋新checkpoint，仍可完成旧up；新候选明确mode-stale，不能重新授予同一手势host权限。cancel仍仅退休原owner，不清对方选区。其余external command／binding的保守策略未放开。

## 证据与失败分类

根`/private/tmp/asd-v2-copy-policy-20261205`，原文与指纹见[证据](2026-12-05-terminal-copy-policy-evidence/README.md)。

| 记录 | 结果／范围 |
| --- | --- |
| 01 | 探针使用无目标-g，只改隔离默认配置，未改活动fixture；负订阅断言失败。不记为产品RED，按已有-t scope纠正 |
| 03 | 明确-t作用到原fixture后，冻结d61e7cd4后端返回mode-refused拒绝本地Down，产品RED |
| 04–07 | 108模块实际native构建；off下导航／搜索／真实拖选完成，内部buffer保留，系统clipboard替身计数仍为初始legacy控制的1；on且未订阅仍拒绝，原shell保持 |
| 08／09／13 | 08是新测试误用不存在Release的编译失败，修正测试。实际Connection/Screen同Session/Run与删除代次、off不产生host intent、撤权后拒绝输入，所有Go owner退休归零；不是Windows实测 |
| 10／11 | 冻结旧后端off/on ABA接受旧up RED；新后端即使同选区和新view仍mode-stale GREEN，原信用退休、shell存活 |
| 12／15 | 12误在默认sandbox运行包含原生case的选择集，7个new-session启动超时；独立结构探针确认loopback errno=1、PTY可用。15使用原授权隔离方式，相同断言通过；没有修改产品绕过失败 |
| 16／17 | 首次完整Go与Go Windows构建失败：链接器／文件写入明确no space left on device，normal14.460s退出1，未运行race／vet／module；保留原JSONL，不写成产品逻辑RED |
| cache-cleanup | 仅删除不被32个冻结角色的resolve路径引用的可再生native debug cache，3,340,730,034B；保存日志／源／冻结产物／Windows target及xwin cache，不清用户缓存或数据 |
| 18／19 | 空间释放后按原断言执行完整门禁／Go Windows，最终均通过；未降低阈值或把局部通过替代全量 |

临时夹具是隔离Unix PTY／真实Main与内存／系统clipboard替身。没有真实Agent内容或用户剪贴板；本地copy buffer为公开合成文本，未写入ASD数据库。部分故障角色沿旧固定夹具，本轮主候选为当前108模块；不把所有角色称为本轮构建。

## 构建与门禁

- 空间恢复后普通232.421s、race243.027s，各3049 pass、2个Windows专用skip，1305个顶层pass；23测试包通过、4个无测试包。vet2.720s、module verify2.720s退出0。
- 951个Go/module输入和32个冻结native角色前后指纹相同；108个owned模块与prepared source／patch匹配，Cargo.lock不变。首次磁盘失败JSONL与角色／源码before清单单独保留，未覆盖成成功。
- 四个Go Windows目标在19构建通过；正常未注册Rust Windows release构建3m23s，9,897,984B，SHA256 `c04a80f22b500322faf9cac1145bb3b6aa1666fa845438d5effe74d41b7497ce`。只交叉构建，不是Windows运行。
- 产品500行、catalog生成及diff检查通过。结束后精确冻结映像路径只读审计0匹配；不是完整OS子进程PID/FILETIME审计，也不因此宣告Windows清理或资源门禁完成。

## 剩余边界

外部copy-command／未知绑定策略仍待收窄，完整A计账／堆RSS／1与5会话／500×200／30分钟资源及B公平性、自动画面同步／transport ACK与UI呈现分离尚未关闭。C已ACK基线行delta／有限resync、D完整portable兼容回退及Windows真实输入／宿主滚动条／8h默认shell纯闲置／Agent退出继续待验。正常runtime1024/2048、base注册及默认v2仍关闭；不宣称Windows现场freeze或timeout已修。
