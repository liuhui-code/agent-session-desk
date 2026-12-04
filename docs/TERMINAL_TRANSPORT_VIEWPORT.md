# 终端传输v2：有序viewport候选

权威为[ADR-0097第4.17节](adr/0097-bounded-terminal-transport-and-independent-health.md#417-viewport操作与重建屏障)。仅显式`OpenPSMuxV2Viewport`选择；正常Dial／backend selector不启用，完整base未验收。它不是全部终端命令、每View独立copy或Windows完成声明。

## 能力与线上合同

`viewport-v1`为bit64，要求base＋`input-receipt-v1`；现有`line-delta-v1`仍是bit32，不受它隐式启用。规范feature顺序将viewport放在line-delta之后。未选择此能力的text/key/paste客户端不发送新字段，原实验输入路径及已发布legacy／compact保持。

resize使用kind=2，沿原输入message ID、request_id、严格input_seq和累计编码字节信用。必填字段：

```json
{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"resize","payload_b64":"","cols":191,"rows":69,"view_epoch":1,"view_seq":1}
```

cols为1..500、rows为1..200；epoch／seq必须匹配当前完整且已ACK的基线。payload_b64必须存在且为空；四个几何字段全部必填、整数、非null。text/key/keys/paste不得带这些字段。长度／schema／身份仍先验证，原32项／256KiB信用及release保留不放宽；不通过CLI解释尺寸、不向shell发送命令。

成功控制结果为：

```json
{"schema":1,"type":"viewport_result","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","cols":191,"rows":69,"native_calls":1}
```

cols/rows是后端原策略下实际生效的pane尺寸，不是请求echo。native_calls为本次原尺寸策略实际调用native resize的总次数，包含策略影响的pane；0合法，表示此次没有发起native resize，不能冒充已调用。该结果表示状态操作applied，不是input_written、Agent接受或宿主显示。尺寸变化还可能在此后被其他client改变，下一checkpoint才是下一基线的权威。

成功结果无需伪造received／queued_items；安全的未执行拒绝沿原input_rejected（例如资源准入／expired）。两者均沿原input_credit累计退休，原Write未退出不释放客户端owner。收到input_written不能替代viewport_result。已知applied／rejected结果不因后续信用／连接失败消失；未取得最终结果而已开始的请求为uncertain，不自动重发。

## 顺序与重建

1. 客户端接管resize时冻结新输入和旧格权限；已接管前序输入继续沿原FIFO。
2. 后端只在同连接全部前序输入取得明确native结果后派发resize；仅交接到native队列不算前序完成。不会为了等待而持State锁做native I/O。
3. 复用原client-size／窗口策略及唯一原native调用；原调用结果由限定作用域的结构观察器汇总。任一native错误可能有部分效果，终止原binding并标uncertain，不做第二次调用／回滚／杀shell。
4. 最终结果及累计信用写出后进入NeedsView；客户端还等待原Write退出才开放一次显式checkpoint请求。结果／信用不能授权旧基线。
5. 下一checkpoint强制新epoch，包括尺寸未变化或安全拒绝；完整应用及ACK后才恢复输入。旧ACK、重复／错配结果拒绝；未开始的本地队列取消可以恢复原基线，已开始的取消沿原不确定合同。

viewport连接组装kind=2期间，ping及不改变基线的事件回执仍可前进；checkpoint／订阅会安全拒绝，不能跨过尚未辨认的resize。未选择viewport的旧实验输入连接保留原分片／只读capture合同。

## 实施与验证边界

Main上的原native resize及parser锁仍同步；监督能撤权不等于OS调用结束，也不证明其他pane不受阻。该隔离／公平门禁、完整Connection／UI适配、copy／pointer／搜索命令、host事件、全预算和行delta仍待闭合，不能开启默认v2。legacy忽略原resize错误的解释未扩大为新成功承诺。

本地Go peer、真实Unix原pane、原native写停滞和Windows交叉构建分别记在[实施记录](testing/results/2026-12-05-terminal-viewport-ordering.md)。Windows Terminal、ConPTY实际完成／取消和默认shell8小时闲置仍须实机验证；本轮不连接或改变用户会话、安装、宿主设置，不推送发布。
