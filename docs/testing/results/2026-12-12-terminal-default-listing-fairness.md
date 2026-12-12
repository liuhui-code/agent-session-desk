# 默认窗格列表的 Main 公平性与结果预算（2026-12-12）

从干净`79884fb9`继续ADR-0097 §6.22。当前目标仍是门槛通过后让普通构建默认可用；本节关闭一个真实本地缺口，不签收整体目标。Windows离线，没有连接、修改用户会话／安装、推送或发布。

## 独立 RED 与修改

`src/server/mod.rs`原`ListPanes`遍历tiled／floating，逐个`term.lock()`，读取未用于列表的mouse／alternate，再把全部结果写进无预算String。带`-F`的同名命令已经走worker，不能代证默认命令。`ListAllPanes`虽不取parser，仍有未计费的行／字符串生产。

`02`真实私有PTY／AUTH／Main／v2双pane中，后台原reader在原`parser.process`之后、原Mutex内暂停900ms；Main处理默认列表时写固定ready字样。前台checkpoint905934µs、默认列表905430µs，250ms原门槛失败。没有放大上限、模拟网络失败或重连。`06`来源预算断言失败；其中历史回归首次因sandbox禁止private listener失败，不计业务RED。提权后`11`证实历史目标82应为191行／31412B，却得到活动pane的0／0。均为公开合成正文，不读用户终端。

- `legacy_format.rs`与`format_task.rs`将真实AUTH和CONTROL的默认列表接入原4项固定worker／原来源scope，不创建假CONTROL、线程或新队列。原deadline、permit、32MiB池、2MiB临时／64KiB字符串／8KiB结果及原writer持有预算均复用。
- `default_listing.rs`通过原解释器固定模板保持默认语法、tiled／float顺序、pane index、实际window index、内容坐标／z、active marker和末换行。全会话默认只需几何／身份，不强行读取历史。`history_size/bytes`使用原target_pane的live_parser，沿原格式变量的live-history政策；不复制history或切真实焦点。
- 需要的parser忙／poison、原Run／pane失效、预算或期限失败，完整拒绝并丢弃已有前缀；不发布假0，迟到不二次回复。未带真实来源的内部handler保持旧合同，未签收所有Main命令。

`12`首轮三次GREEN后补CLI断言，`14`真实CLI仍exit0，是下一条真实RED。仅默认语法调用精确错误记录校验，失败非0；任意`-F`同名文字仍是数据。`list-panes -a`复用原listing_io完整AUTH／EOF／UTF-8／2MiB缓冲及每server3s／全枚举4s绝对期限，保留500ms连接上限并服从剩余时间。明确connection-refused才沿原规则清registry；忙／超时／半帧不删除活会话。多server仍逐个发布已完成结果，后继失败非0，不声称跨server原子。

## 有界夹具、失败与源码对应

`prepare_metadata_fixture.py`只对fresh、逐项SHA相符的源注入：公开0x1d、固定900ms、数字pane ID和固定ready／returned，且必须有显式私有路径。新增Main marker只记录默认列表到达，不改请求、结果、AUTH或native调用。正常runtime没有该模块，不得把fault artifact放入bundle。准备器测试检查原锁／process、marker、源不变和symlink／未登记／变更拒绝。

`18`新增golden测试误用了不存在的base_index字段，编译失败；`22`改为原window_base_index和清除显式index后定向通过。该改动只有cfg(test)文件。`26`在编译结束前读artifact的StopIteration是观察脚本错误，未算产品执行；随后等终态再冻存。错误日志保留，不把它们并入业务RED。

`28–32`从固定输入重新准备verified／fixed／fault／upstream-tests，核对301／301／302／1711成员。正常／fault旧副本与fresh唯一差异为上述cfg(test)字段修正；恢复测试树逐字节一致。采用fresh准确内容／manifest后`33–36`重新实际调用Cargo：Unix release、Windows release和fault均fresh=true，实际产物逐字节与已冻存一致，证明没有误用旧产品代码或替换runtime。原MIT固定源20aa1d7254ee93f64dafa059ef89341d9767470a、发布源SHA536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767及Cargo.lock858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e保持；没有复制iTerm2代码。

## 已执行的定向证据

`24`三个完整回合通过真实AUTH、CONTROL和CLI：busy只回一次完整拒绝、后续CONTROL的all-pane身份仍可读、解锁后原scope／shell及双pane列表恢复，自定义-F错误文字正常输出。全部前台请求及忙列表在暂停结束前完成：checkpoint2520–3513µs、input1022–1434µs、独立CONTROL16327–18720µs、忙列表3325–4320µs。仅三样本，报告范围，不生成分位数。

`25`真实`-a` CLI对隔离TCP peer的7个场景及top-level共8通过：完整、精确busy、同名-F数据、半帧、坏UTF-8、超限、700ms延迟完整回复。它使用强制Unix的Windows式registry文件名镜像，只验证协议与CLI，不当Windows枚举或真实server证据。`27`五项Rust定向通过：来源预算、目标历史、float／Unicode／index／换行、8KiB结果拒绝、精确错误与会话名不混淆。

## 完整验证与产物

`31/37`恢复的完整Rust **4911通过／95失败／1忽略**；上一轮4906／95／1。95项失败名称完全相同，无新增或消失，原large-paste合同冲突及其他环境／历史失败仍保留，不能把本地完整套件标为全绿。

`41`正常无fault runtime：17个top-level各三轮，含subtest共132通过／0 fail／skip。`42`新旧Go×当前／Alpha5 native runtime三轮9通过。`43`显式profile backend 78通过，包含原有普通OpenTerminal owned Unix PTY、wheel／copy／pointer和准确Windows三文件验证。`47`普通profile拒绝新candidate，`48`旧bundle在新显式pin下预期失败，保护program-only跨runtime；它们不是实际安装／apply／回退。

`40`Go／race各2939通过／230跳过／0失败，新增两个opt-in不设环境时明确跳过；vet／mod verify／500行及12项准备器通过。初次catalog报四份派生文件stale，保留原日志；按原工具render后没有Git内容差异，`45/46`339结构检查通过。不更改case ID／design状态，也不把它当339产品案例执行。

`20/34`Windows release以及`58/59`Main／portable-pty lib测试程序的no-run交叉构建通过，未运行Windows。`50–52`在其他本轮构建／原生回归终态后，以原三项测试五轮／20场景复跑，含top-level共23通过／0 fail／skip。10000普通输入各轮p99为276–345µs、max405–591µs；5000真实停读TCP下输入p99为260–379µs、max435–612µs。5个普通120×32 view的backend RSS增量2998272–3198976B（原8MiB帽内），一个dense500×200为14012416–14270464B（原16MiB内）。所有view关闭后Go quote五轮均0，OS RSS仍较零view多13709312–14016512B；不标0或完整寿命回收。显式32MiB池也不是多进程RSS总帽。普通默认仍关闭。

`53/60`在资源测量之后另跑原实际Go renderer／本地form的正常与100ms慢sink五轮：11通过／10样本，无fail／skip。它是受控宿主写出／本地表单边界，不是Windows Terminal最右侧滚动条／真实paint证据。`54`正常无fault runtime负控准确失败于“actual listing/parser pressure not established”，不计公平性GREEN。`69`精确私有image审计无剩余匹配，只读comm、不读argv／env／发信号；它不是完整shell／进程树寿命审计。

`23/36`无fault Unix release 7448280B／SHA256 `57e3ecb4724e204353624bacf067520d0cdb85f20dcc9f2c2e59d8cae3579ab8`；Windows release10569728B／`ac29daf8daa733f81ccc220c164a1a2f7a2e9d689aeb19d115541f48f0aa9392`。ConPTY119608B／`e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`，OpenConsole1089336B／`b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`。只推进显式验收profile pin；普通profile不变。fault为26537128B／`de6dff6d252b4a11d7cf576b0720b14773f77db094d92363c7a571e24c3a63d1`，不交付。

## 剩余门槛

内部status／原async shell cache的线程和输出、mouse进程／console查询、mixed legacy多pane布局捕获、长期option／env／动态状态及其他命令producer的完整预算仍可在本地继续。Windows固定整包升级回退、真实shell／Agent键鼠／剪贴板／IME／切换、慢宿主反馈及8小时原shell闲置未执行；不能由本节锁等待／跨构建代证，也不宣称所有Windows LINK／freeze已修复。普通无标签默认按ADR §9，目标保持未完成。

[可复跑证据索引](2026-12-12-terminal-default-listing-fairness-evidence/README.md)保留原始失败、复验与两层摘要；实现／ADR／证据本地提交为`cf772f1a4e68e0de15b1d5540d0769828181b5f1`。在该干净提交实际交叉构建ordinary／`transportv2runtime`各四个Go Windows程序（asd／asd-launch／asd-fixture／asd-pet），8份buildinfo的revision准确且vcs.modified=false。`build/transport-v2-default-listing-cf772f1a-20261212`保存八程序、准确三文件runtime、301成员确定性source ZIP／manifest和MIT LICENSE共14份，逐项大小／SHA见`92/93`。ordinary与candidate的runtime合同不同，这些是配套复验材料，不能当作普通默认便携包或Windows安装／回退验收。没有推送、发布、替用户更新或启动会话。

后续本地入口继续是mouse原生归属／console查询、DumpState自动命名、内部status／原async cache、mixed legacy布局捕获和长期状态预算。Windows外部条件缺失没有被用来停止这些本地事项；本节是继续进展，不是整体完成或blocked。
