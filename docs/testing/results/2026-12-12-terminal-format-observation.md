# 终端 v2：格式元数据的锁与首次复制

从本地`e614c072`接续ADR-0097 §6.18，保留已有updater、删除、键盘、链接和传输修复。无推送发布、Windows连接或用户会话／安装操作。普通无标签默认仍为旧路径，目标保持未完成。

代码／ADR／首批证据保存在本地`add777a7125649bf3e8f9932494a158af7659869`。40／41从干净提交构建普通／显式transportv2runtime的asd、asd-launch、asd-fixture、asd-pet共8个Windows程序，逐项核对相同revision和vcs.modified=false。配对材料`build/transport-v2-format-observation-add777a7-20261212`共14文件：8程序、三个runtime文件、291成员逐字节校验的确定性源ZIP、manifest和MIT许可证。它是本地审查材料，普通程序与候选runtime仍有不同合同，不是可发布portable或Windows原生升级／回退验收。

## 已证实的断点与修复

`pane_current_path`仍在Main使用parser的阻塞锁。公开fixture持锁500ms；旧真实格式求值等待 **500.611326ms**，100ms断言RED。改用既有scoped try-lock并立即传播失败，GREEN单次观察 **159µs**；解锁后的同一fixture可再次成功求值。这是本机真实解释器的采样，不是Windows物理输入时延或分位数。原非scoped锁语义不变。

`pane_path`和current-path曾在裁剪前克隆路径。将128KiB公开合成路径写入真实parser状态，求值`#{=1:#{pane_path}}`，表达式只请求保留1字符，但旧实现先克隆 **131072B**，之后才被后续预算拒绝；64KiB最大单次分配断言RED。`format_text::copy`在首次拥有借用路径／shell-command副本之前按既有预算准入；超限sticky拒绝，不以空值成功。两个路径getter的同条件GREEN均拒绝，最大测得单次分配 **224B**。测试另外确认无scope完整路径语义保持；合成路径不是从用户终端读取。

没有新线程／队列／协议cap或上限变更，不截断parser的路径，不改格式副作用／owner／Session、Run、pane身份政策。**原生进程树、PEB目录和WSL registry查询尚未全部移出Main**；本轮不能据此宣称原生慢调用公平性已闭合。

## 验证与来源

[原始日志及复跑索引](2026-12-12-terminal-format-observation-evidence/README.md)保留两次RED、GREEN、固定源和构建检查。17项针对性Rust回归通过（两个新增行为、原锁恢复及14项既有格式合同）；完整恢复套件 **4880通过／95失败／1忽略**。39按名称对照前轮4878／95／1，没有新增或消失的失败。四项既有大paste合同冲突及其余环境／历史失败没有跳过、放宽或称为全绿。

新增Go原生夹具经实际私有PTY→OSC parser→AUTH/CONTROL格式worker，核对路径与命令名的Unicode／空格、超限整次失败、恢复后的同一控制连接和原shell PID。27首次把异步`%output`通知计入8KiB命令回复而遇到short buffer，是夹具分类缺陷；改为最多2MiB结构扫描，仅丢弃完整PTY输出通知，不保留其正文、不扩大产品结果上限。28在旧runtime通过，说明其外部结果合同与本轮一致；分配前准入的RED来自前述真实解释器分配探针，不能把该原生夹具说成旧runtime原本返回成功。

31最终优化候选14顶层×3轮=42顶层，另54子场景，共 **96通过、0失败／skip**。包含原有700ms后台格式等待、4个CONTROL共存、typed／raw副作用保护、64KiB精确paste、完整列表故障、同步输出及新增OSC回归。raw checked后台700ms期间兄弟capture **689–906µs**、输入 **351–518µs**、独立CONTROL **11519–12103µs**；3轮公开样本，不是Windows反馈分位数。

32新／历史Go客户端与新／Alpha5原生runtime三轮互通9项通过；33显式tag完整backend包78项通过，包含真正owned Unix PTY普通OpenTerminal／wheel／copy／pointer。它不等于无标签默认或Windows执行。26普通Go／race各 **2939通过／221skip／0失败**；原生opt-in在基础套件skip，与31的实际执行分开。vet、go mod verify、500行、339目录结构及10准备器测试均通过；目录仍是结构检查，不改设计用例not_run状态。

42使用会在成功拒绝旧bundle后返回0的negative测试，外层驱动却误期望exit1，保留该驱动错误；43改用要求精确当前pin的独立profile测试，旧bundle因摘要不匹配按预期exit1。33的新bundle通过。两次都只读文件，不做安装、apply或repair。

固定Alpha6源ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、固定MIT上游commit `20aa1d7254ee93f64dafa059ef89341d9767470a`与测试tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。原临时归档已不存在，重新下载公开固定URL并核对hash；没有改用新版本。旧Go模块缓存与1.27.4工具链标准库源码也缺失，20／22／23保存setup失败（非产品测试失败）；21按原go.mod／go.sum恢复模块，25按Go官方发布大小／SHA256恢复同1.27.4工具链到隔离目录，未改依赖。Windows首次交叉构建14在旧缓存缺文件时触发SDK metadata请求并DNS失败；保留日志。复制现有本机cargo-xwin缓存到新的隔离目录后继续，未修改用户全局缓存。13／17完整优化native与Windows runtime、24完整Windows Main测试目标no-run均构建成功，不能算Windows执行。

本轮最终候选仍无fault／spy；291生产源成员、1701恢复测试成员与前轮Cargo.lock一致，仅format.rs／format_text.rs及对应Rust测试改变。

| 产物 | 字节 | SHA256 |
| --- | ---: | --- |
| native optimized psmux | 7415432 | `8d3ac2b6503d700f3aef7c9fb11118cc0ff82d92d9f04bc5d65ae91fd6b32fee` |
| Windows optimized psmux.exe | 10525696 | `1a060e04ccc175358f7fe74238455c04f44acbb31741aa960dc7fd907e5e35b0` |
| conpty.dll／OpenConsole.exe | 原pin | 30完整摘要，未更换 |

仅显式transportv2runtime验收pin对应新Windows产物，普通默认仍关闭。本轮未重复上一轮20场景／5轮的资源基线，不把历史资源结果记成新执行；原生慢格式／输入公平性仍单独回归。

## 剩余完成条件

继续隔离getter内原生查询并保留原child／pane身份、期限及预算；补动态status／订阅／长期状态和其他CONTROL产物的完整预算，核对四项旧大paste合同冲突。Windows整包实际升级／回退、普通shell／真实Agent键鼠IME剪贴板、慢宿主、8小时普通shell闲置恢复仍需实机。达到ADR适用门槛后才切普通无标签默认和匹配runtime，复验普通cmd/asd→OpenTerminal入口；本轮没有把显式候选当作普通默认。
