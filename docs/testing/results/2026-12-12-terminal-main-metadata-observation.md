# Main 元数据观察、后台 parser 与命名 pane（2026-12-12）

从干净本地`1a4d3911`继续ADR-0097 §6.21。上一轮是真实进展；本轮继续实际实现，不连接Windows、不读用户终端／表单、不操作用户安装／会话、不推送发布。普通无标签v2默认仍按门槛关闭，目标未完成。

## 已复现的链路

§6.7单pane capture的try-lock和§6.20格式worker不覆盖Main其他观察者。固定源`src/server/helpers.rs`的OSC52 drain、标题传播、active progress，以及`src/window_ops.rs::update_mouse_proto_owner`仍直接等待parser Mutex。后者由Main的PTY_DATA_READY数据tick遍历每个tiled／floating pane调用，后台pane也能挡住前台。

原helper／原AppState、另线程占原parser锁500ms的RED分别为：OSC52 510.026ms（`05`），标题504.012ms、进度500.026ms（`15`），鼠标归属501.146ms（`25`）。30ms门槛不放宽。它们是实际生产函数，不是只测Mutex或替身实现。

真实private PTY／AUTH／v2双pane：测试副本在**原**pane reader持锁、完成原`parser.process(&bytes)`后暂停900ms；数字pane ID和ready／returned文件确认命中后台pane且压力实际存在。等150ms跨过原100ms housekeeping，然后前台checkpoint／原生输入／独立CONTROL。`07`原checkpoint758973µs，`16`只改OSC52仍752798µs，250ms门槛失败；原shell及deferred server clipboard都保留。普通程序不能建立此压力，不把没有暂停当成GREEN。

`20/21`仅采样fixture backend的原PID，清除参数／路径／header，保留符号计数：`run_server → tree::for_each_pane_mut → run_server closure → window_ops::update_mouse_proto_owner → Mutex::lock → __psynch_mutexwait`（该枝197样本）。这证明还有一个真实Main等锁点；采样计数不是延迟分位数或Windows调用证据。原私有raw sample已删除，仓库只留脱敏帧。

## 修改

`metadata-observation.patch`独立适配固定MIT psmux源码：

- OSC52未取得parser锁不take，继续查其他pane；保留原parser内一次性payload供后续100ms housekeeping消费。单pane不重复消费；跨pane仍为每轮首个可取得项，不能承诺全局到达顺序。`set-clipboard`策略及真实宿主权限不变。
- 标题忙时保留旧值、继续其他窗口，下次观察重试；进度忙时没有观测，builder不发送虚构`0;0`。固定旧client仅在Some值时发host OSC，不因缺字段重置宿主。
- 鼠标mode和alternate在一次try-lock里同时读取；忙／poison不改owner或wheel授权，避免读不到时误判撤权。放锁后复用同一alternate值，不重复锁。原reader在放锁后递增data-version、设置PTY_DATA_READY并wake Main，正常解析的转换仍会再观察。没有新增轮询、worker、持久cache或无界队列，native进程归属／libuv策略保持。
- 实际模式恢复验证发现命名后台pane返回`mouse_any_flag=1`、`alternate_on=0`（`37/38/42`）；固定源alternate读active pane，原解释器`43`也复现目标82本应1却为0。改用既有target_pane解析，覆盖命名／列表和既有floating选择，不切真实焦点。该修复解决数据作用域错误，与Main等锁分开。

代码入口为本仓库patch、`metadata_fairness_native_tests.rs`、`internal/terminal/metadata_fairness_backend_test.go`。后者只使用公开合成OSC及本应用server paste buffer；没有系统剪贴板、外部编辑器、Agent或宿主设置调用。fault只在`prepare_metadata_fixture.py`新副本内启用，正常candidate不含该模块；两项新准备器测试检查原锁／原process位置、完整SHA、源不变和变更／symlink拒绝。

## 测试适配与失败保留

`04`在构建未完成时读取artifact，StopIteration，是观察脚本错误，`05`等待构建终态后才是RED。`06`bare `%N`无法由新CLI进程定位server，改为固定源已支持的`session:.%N`后`07`命中真实压力，保留错误日志。`11/16`只改OSC52并未使端到端通过，不能以单helper GREEN签收。临时owned sampler代码已移除。`37/38`加真实模式校验后又失败，未删除该断言；用原解释器找到alternate目标错误后再修复。源、旧／中间／封版artifact严格分开。

封版采用`sealed`／`sealed-fixed`／`sealed-tests`／`sealed-fault`。`51`核对299生产成员、1709恢复测试成员、190个owned模块，fault独立300成员；全部逐项SHA一致。固定发布源SHA `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，MIT上游`20aa1d7254ee93f64dafa059ef89341d9767470a`及锁文件`858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`不变。没有复制iTerm2代码。

## 继续开放的范围

本节不是所有Main／原生调用已隔离。`update_mouse_proto_owner`的原进程归属／libuv console query仍需worker化；内部status表达式、原async shell cache／线程、bare ListPanes等其他结果producer及长期option／env／动态状态预算仍可在本地继续。复制历史／native输出总预算不能由本节签收。Windows实际API、真实shell／Agent键鼠剪贴板／IME／切换、整包升级回退、慢宿主反馈及8小时原shell空闲仍未执行，普通默认未推广，不将本地锁等待当成所有Windows LINK／freeze的现场根因。

## 封版已执行结果

`50`六项定向通过：三类metadata非阻塞／原值与one-shot恢复、就绪foreground不被busy background阻挡、鼠标owner保持与同锁快照、命名／列表alternate及焦点保持。`52/62`完整Rust为**4906通过／95失败／1忽略**，对照上轮4900／95／1，95项失败名称相同，无新增或消失；四项旧large-paste合同冲突及其他环境／历史失败继续保留，不标全绿。

`53/54`最终相同输出（含真实alternate／AnyMotion／OSC52）的双pane对照：旧checkpoint757381µs且目标flag错误`1|0`；封版fault三轮checkpoint2132–2807µs、input725–1022µs、独立CONTROL13169–17903µs，均在原900ms暂停结束前完成。解锁后原server clipboard只消费一次、后台flag为`1|1`，原scope及前台shell PID保持。三样本只报范围，不生成分位数；input是原writer提交结果，shell实际回显marker另验证，不冒称Agent接受或宿主绘制。

正常无fault release与故障探针严格分开：`55`原生PTY／CONTROL／checked／legacy／paste／同步输出／OSC元数据／订阅，16个top-level各3轮共108通过／0 fail／skip；`56`新旧Go × 当前／Alpha5原生runtime，3轮9通过；`57`显式profile backend 78通过，含准确三文件、普通OpenTerminal／wheel／copy／pointer的owned Unix PTY。`60`旧bundle在新pin下预期拒绝exit1；`61`普通profile不接受新候选的保护通过，不是安装／apply／升级回退。

`70`普通Go／race各2939通过／228跳过／0失败，新增native opt-in未设置时明确跳过；vet／mod verify／源文件500行／catalog339结构及准备器12项均通过。catalog不代表339产品案例已执行。`47`Windows release、`58`Main和`59`portable-pty lib no-run交叉构建通过，未运行Windows。

最终无fault Unix候选7448256B／SHA256 `ba8da0ee15a061f5039add6c3e1f4a154f4d38a229607656664a977d0a4455df`；Windows候选10567168B／SHA256 `a030a6e6077dc640754a04b86d24ee704b4b53b0bd416636867c551327a25d41`。ConPTY 119608B／`e971856f…`和OpenConsole1089336B／`b17e48b0…`不变（完整`49`）。只更新显式验收pin，普通默认仍关闭，program-only跨runtime拒绝；中间`final*`并非本节封版产物。

### 同条件资源与受控慢 sink

其他自有编译／测试结束后，`64/65/66`复跑原三项资源测试、五轮／20场景（含top-level共23 pass／0 fail／skip），原窗口、style密度、慢TCP及门槛不变。10000普通输入各轮p99为247–336µs、max275–649µs；5000真实停读TCP输入p99为230–506µs、max394–839µs。5个120×32普通view的backend RSS增量2928640–3067904B（原8MiB内）；一pane500×200密集view为13852672–14114816B（原16MiB内）。全部view关闭后Go quote五轮均0，OS RSS仍较零view多13664256–13881344B，不标0或完整寿命回收。32MiB为每backend显式池，不是多进程RSS总帽。

`63`无fault release负控正确失败于“actual parser pressure not established”，不计公平性通过。`67/68`另在资源采样结束后运行既有五轮正常／100ms慢sink模型（11 pass，无fail／skip）；它验证受控Go renderer／本地form，不是Windows Terminal右侧滚动条或真实宿主paint。所有样本按Package／Test拼接Go JSON片段，不以缺失数据补零。

准备器审查另以`71`复现root symlink在resolve后丢失类型信息。拒绝root symlink改在resolve前执行，`72`全部12项准备器测试通过，原文件／未登记／内部symlink检查保留。`73`从相同常规固定源再准备，300成员及manifest与已构建fault逐字节相同，未重记一次runtime执行；该测试工具修正不是产品终端故障。`69`精确只读检查17个私有runtime／test image路径，无剩余匹配；不含argv／env／信号，也不是完整shell／进程树或OS寿命验收。

## 本地交付记录

实现／ADR／证据提交为`ffdeff1dbee9ed9b387a3087eb40c1c717df37cc`。在该干净提交上实际交叉构建ordinary／`transportv2runtime`各四个Go Windows程序（asd／asd-launch／asd-fixture／asd-pet），8份buildinfo均为准确revision及`vcs.modified=false`。`build/transport-v2-metadata-observation-ffdeff1d-20261212`保存八程序、准确三文件runtime、299成员确定性source ZIP、manifest和MIT LICENSE共14文件；逐项大小／SHA见`92/93`。ordinary与candidate的runtime合同不同，这些不是可直接日常升级的普通默认便携包，更不是Windows安装／回退通过。

[完整证据索引](2026-12-12-terminal-main-metadata-observation-evidence/README.md)保存每个阶段及两层摘要。后继本地入口具体是：`window_ops`的native鼠标归属／libuv查询、Main DumpState自动命名分支、`helpers::expand_status_formats`及原async shell cache、bare ListPanes producer、legacy push的多pane布局捕获及一般CLI resize。它们不因六项观察回归通过而被标成已隔离；长期option／env保留预算和Windows实机／整包／8小时门禁仍按原计划逐项继续。普通无标签默认尚未切换，目标保持未完成；没有推送、发布或更新用户安装。
