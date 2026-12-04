# v2控制台按键作业与原生完成凭据

2026-12-04，基线`b4c4a98`，继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D。Windows离线，本轮不连接、不操作用户会话／安装／剪贴板，不推送发布。正常v2入口、base能力和默认Dial保持关闭。

## 已确认的源码缺口

固定psmux源的`send_modified_key_event`／`send_modified_enter_event`构造两条down／up记录，请求WriteConsoleInputW写2条，却以非零返回且written≥1作bool成功。部分single-key handler直接在Main调用它们，绕过原pane-writer；因此仅增加“同步成功”标记无法保证与前面的bytes／paste有序，也不能用原NoQueuedEvidence冒充原生完成。

本轮将这些handler在v2预付范围内选择的逻辑按键封装为原writer上的NativeKey作业。来源仍是原后端字符／修饰／Enter与既有fallback，客户端未提供PID或raw Win32记录。原worker在FIFO位置调用observed helper，完成后沿原fence、input_written及退休信用返回；queued_items=1表示一个原生作业，wire和Go InputResult字段不增加。生产callback为零捕获函数，不新增执行线程／每键任务。

128 B及实际Tracked<Queued>大小在原操作开始前预付。旧legacy未预付路径沿原单次API／bool行为，未被当作新FIFO或完整混合client保证。原InputPolicy、BTab、Unicode／IME文字和paste路由保持，不新增键位映射或扩展键盘协商。

## API结果与不重放合同

Context7先resolve／query Win32索引；返回的是WriteFile资料，未作为WriteConsoleInputW证据。实际使用[微软Console官方文档](https://learn.microsoft.com/en-us/windows/console/writeconsoleinput)（核查2026-12-04，页面标示2021-02-12）：参数报告实际写入记录数，非零表示成功，零表示失败；文档未承诺失败时没有副作用。因此失败计数不能用来授权整键fallback，这属于保守推断，不是本轮Windows测量。

| 观察结果 | v2处理 |
| --- | --- |
| Attach／handle前置失败，API未调用 | 由同一worker走原fallback一次 |
| 首次API明确成功且写0条 | 走原fallback一次，不无进展循环 |
| 成功写1条 | 只续写原数组offset=1、length=1；不重发down |
| 最终两条均完成 | native作业成功，原fence确认后返回written |
| 部分之后无进展／失败、非法条数或首次API失败 | console-uncertain，不走另一通道／整键重试／猜发keyup |

同一pair最多两次API调用，有正进展才继续；不是跨操作重试或重放。KEY_EVENT成功只证明进入console输入缓冲，仍不表示Agent读取、接受或屏幕显示。官方说明该OS缓冲可以动态增长，本轮在途记账不等于OS缓冲／RSS硬限；Windows资源门禁继续保留。

每个作业的Reporter复用原Completion allocation，local ConsoleWrite错误与原fence竞争单向提交。已知owner终态优先，迟到成功不能覆盖；这个局部API错误不把正常pipe或后续其他操作标坏，真正pipe错误保持原共享失败合同。期限／关闭不证明API取消，job／Reporter继续保留在途owner，不能用丢回执或重连退费、补发、杀shell。

## RED／GREEN与证据边界

- 从原“至少一条即成功”的解释构建分类RED：1条被误当Complete；新规则要求完整pair，或明确Empty／Uncertain。初次将unit子模块当根入口的编译错误单独留作harness错误，未计产品RED。
- 新writer API缺失的编译RED后接通原队列；续写函数缺失的RED后，callback仅看到(0,2)→(1,1)。零／失败／越界条数／部分后停滞均有界终止，不回到offset0。
- 最终原队列／remainder合同74项通过，含：前序byte停滞时API不抢跑；B→native→A顺序；完整pair不再写fallback；只有known-empty可fallback；partial／failed不补发且下一pipe操作正常；API受控停滞时独立pane可前进，drop原writer后owner仍保留、迟到成功保持ClosedUncertain。这里用受控callback，不是实际Windows API，独立pane也不证明Windows全局console lock无争用。
- 新`check_console_input.py`抽取原platform helper／实际记录构建与新continuation，API及布局查询用惰性替身。7项通过，包含共享4项policy；断言第2次请求只有原up记录、旧bool入口仍一次调用。不是物理VK／scan映射或真实console事件验证，也不和74项相加。最初CreateFileW替身签名错误及未替换user32链接的两次harness失败完整保留，均未改产品函数来迁就测试。
- Go安全失败白名单新增input/console-uncertain，原诊断回归先RED再GREEN；任意peer文字仍脱敏，操作状态／输入信用／不重放政策不变。

原函数取自固定psmux Alpha 6 ZIP，MIT notice随harness生成物保留。微软文档只归纳／链接；主流终端依据继续沿ADR第11节固定来源，不复制iTerm2源码，不修改依赖或许可证。

## 兼容和仍须完成

| 路径 | 本轮边界 |
| --- | --- |
| 新v2预付KEY_EVENT分支 | 原worker FIFO、实际完整pair或原fallback、fence／信用；原队列及函数替身分别验证 |
| 常规text/key/paste | 既有字段／预算／身份合同，普通本地PTY回归另在全量中执行 |
| legacy直接调用 | 原单次调用与bool解释保留，不享有新FIFO／完成承诺；不宣称partial问题已对旧包修复 |
| Ctrl+C控制事件／ETX | 原路由未改，不新增／重复生成控制事件；不能由本轮扩大为所有Win32路径完成 |
| Windows全局console lock、同步mode query、PID生存期 | 未作实机验证；仍属完整隔离／公平性及D门禁 |
| UI／host、copy／pointer／release、yank、全池、自动推送／delta | 仍待接通与验收，不能因局部native job可运行就公布base |

没有真实Agent、Windows实体输入或8小时默认shell闲置证据，不宣称用户Ctrl+V／timeout／freeze已在现场修复。现有updater、删除、Markdown、提醒成果保留；仍有可本地推进的完整目标工作，不因Windows离线标整体阻塞。

## 最终检查

最终Go ordinary 2787 pass／2条件skip（165.791s），race同为2787／2（159.953s）；各23个package通过、4个无测试。两项skip为Windows PATH／PATHEXT条件测试，不计Windows执行。vet（0.927s）、go mod verify（2.206s）通过。821份仓库Go源码／根模块输入在检查前后完全相同；该数含归档参考源，不等于产品编译单元数。

最终输入schema合同51项、原queue／remainder合同74项、函数API替身7项分别通过；共享policy不相加。正常未注册入口及另8个隔离测试角色均构建通过；冻结源185文件（fault为186）、76个owned模块逐项一致。固定ZIP SHA256为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，累计patch为`c3405462cedbea895287518d8301ccc1a7659cc84ab292058f26e763fb078682`。before-pair来源／构建与最终verified来源分别归档。

Windows交叉构建成功：ASD 27,096,064 B，SHA256 `d33969be071c26e4b6d7b219400dcca979dbabdff521e80f3c0c6863b0341652`；psmux 9,790,464 B，SHA256 `3d047719368a779fb8d739ab23170bd3e97f164082d2a9163f1254b71000ffe0`。正常runtime没有注册v2；未执行／安装，不是完整便携包、升级或实机验收。

原始RED、harness错误、最终输出、源码清单与产物摘要保存在[证据目录](2026-12-04-terminal-console-evidence/README.md)。文本日志gzip原样保存并逐份解压比对；不采集用户终端正文。全部已知检查作业已结束，精确任务路径／编译器清理审计无匹配，不操作用户进程。

生产源码500行检查通过；owned Rust共95文件、最长473行。目录校验339 cases（217 ready／122 needs_decision）通过，保留designed／not_run，不据此宣称产品执行；10份相关文档链接无缺失，diff空白检查通过。
