# v2整次粘贴、预付预算与原native队列

2026-12-04，基线`b363d5d`，继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)完整A～D目标。未连接Windows、操作用户会话／安装／数据或剪贴板，未推送发布；正常v2入口及能力广播仍关闭。

## 实际断点与修复

text/key预付只容纳一次native写入。把Paste接到相同预付会在64KiB正文启用bracket时失败：正文＋标记为65,548 B，而单块限额65,536 B，第二次写入没有预付容量。隔离原AUTH／Main／VT／pane-writer的实际RED得到`observed_bytes=65536 expected_bytes=65548`，Go结果uncertain且未归还信用；这证明候选原操作不完整，不是用户Windows已发布版现场复现。

本轮新增显式`SubmitPaste`／operation=paste，保留原UTF8与换行至后端。原live pane决定bracket和Windows route，原Paste handler归一LF／CRLF为CR，不追加Enter、不读系统剪贴板。Go共用text/key的FIFO、原目标、32 owner／30普通项、248KiB准入及原Write／native fence／累计信用；空串不花身份，非法输入提前拒绝。只读factory和copy模式仍拒绝实际粘贴，不能借Paste消费或退出复制UI。

Main操作前取得一或两块native Hold，按source_bytes+12最坏量预付；第二块失败则回滚全部，开始标记不入队。每块≤64KiB、原writer≤256KiB和32MiB总池均不提高。共享64KiB工作区覆盖原pipe scratch及原Windows注入器固定块数组，由Main和在途Hold共同保留；原生调用未结束就不能因UI／调用方关闭退费。无新执行器／每paste任务或无界补发队列。

queued InjectPaste接管已付String容量，原worker处理成功或按原UTF8 consumed offset仅补未消费后缀；源CRLF／非BMP字符不能因为fallback重投。沿原fence和退休信用返回完成；没有用一次入队、API缺结果或控制pong代替native成功。原paste debug正文预览已移除，只留长度／route等结构；原PTY trace本轮未启用，没有新增终端正文诊断。

## RED／GREEN与运行范围

- Go API编译RED→合成peer GREEN：一个完整paste保留原25 B Unicode／C0／换行，等待written与独立信用；空串／无效UTF8不花输入身份。wire encoder另验64KiB、超长及shared预算，未提前归一／切片。
- Rust schema从text/key-only拒绝paste的RED（50 pass／1 fail）到接受Paste，仍验证canonical base64、UTF8／大小及identity／input_seq。未知操作继续拒绝，不更改旧text编码。
- 原服务单次text预付的实际65,536／65,548 B RED，新的整次预付在同条件GREEN。关闭bracket的小25 B源（CRLF／LF、界／🐈、NUL／ETX）得到24 B；开启得到36 B。64KiB正文在关闭／开启时分别完整得到65,536／65,548 B，native written items为1／2。前台raw reader精确比较后另观察150ms额外可读输入，未发现重复；原shell PID及非export token保持。
- 最终另覆盖64KiB源内CRLF归一、非BMP UTF8跨native分块边界；结果与最终完整Go记录一并单列，不以原四组结果冒充该新增用例通过。
- 精确抽取原native queue／remainder的合同67项通过，含2个预算及4个整次paste回归：BEFORE→两块paste→AFTER保序；只有一块可用时完整拒绝、之后可正常粘贴；五个partial inject消费位置／CRLF／非BMP后缀无重放；drop原native writer（模拟pane关闭）后在途payload／workspace仍收费、结果保持ClosedUncertain。该关闭用例不是UI View关闭端到端验收，后者不应停止原Run。injector是受控替身，不是Windows API执行；同套件含一个自有Unix shell PTY，共享模块不与schema计数相加。
- 复现时还发现已知input handler/native失败在Go统一变成`peer: refused`。独立诊断RED→GREEN仅增加固定白名单常量，区分handler/native不确定、fence／来源和四类输入超时；任意未知peer文字继续脱敏，不改变InputResult证据或重试政策。

## Windows构建问题与兼容

首次预算断言引用未启用的windows-sys Console模块，MSVC交叉构建RED（E0433），日志保留。改在原`inject_paste`函数内按实际KEY_INPUT_RECORD结构／INJECT_CHUNK计算，移除额外SDK引用，不增加依赖feature或改变注入行为。最终源码重新冻结、九角色及Windows构建另验，早期产物／日志与最终源明确分开。

| 组合 | 本轮行为／边界 |
| --- | --- |
| 新显式Go＋新隔离服务 | text/key/paste共用同一有序交付和信用；上述Unix原生／受控注入分别取证 |
| 旧只读v2 factory | 无Paste权限；Probe仍保持原request身份 |
| 旧text-only／key开发服务 | paste不能使用；失败不降级重放，开发构建须成对 |
| 正常legacy／compact路径 | 线格式／原paste路由不改；共享writer新增保留字段，debug正文预览移除；不获得v2回执保证 |
| Windows queued InjectPaste | 源码沿实际模式／宿主build／既有设置，原部分消费fallback；本轮用受控injector验证队列语义 |
| Windows真实API／ConPTY／宿主PasteMsg | 未执行；交叉构建不代证，未宣称用户Ctrl+V现场已修 |

无SQLite／TOML迁移、runtime profile或updater部署。原updater、删除撤销、键盘、Markdown、提醒成果保留。仍须完成Win32按键直达证据、copy／pointer／release、UI焦点／Run／删除代次／排空、host／yank、A2全池／共同饱和、自动推送、行delta与Windows整包／实体反馈／8小时默认shell闲置。当前仍有可本地推进的工作，目标不标完成或因Windows离线整体阻塞。

## 最终检查与附件

最终普通／race均以`-count=1`执行：各2787 pass／2个Windows条件skip，分别167.166s／162.717s；各23包通过／4包无测试，vet及module verify通过。821份仓库Go源码及根模块输入前后完全相同。两项skip仍为Windows launch environment／script边界及PATH/PATHEXT；没有执行Windows build-tag。339目录仍designed/not_run，不回填本地执行为Windows通过。

最终五组reader结果在普通／race分别复验：25 B源得到24 B／36 B（bracket off／on），64KiB源得到65,536 B／65,548 B；带CRLF及跨native块的非BMP源65,536 B得到65,547 B。三种≤64KiB结果native written items=1，两种跨块结果=2。结果来自原owned PTY／exact reader匹配，不是吞吐／用户可见延迟或Windows实体测量。

固定ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；最终累计patch `a46a62815d8f869c0a6b59f86a3c14ee8d29b1a56dfdec28406fbfb8dcddb89a`。74个owned模块及九份最终角色源码逐项核对；普通183文件、fault184文件。schema／assembly／ledger／payload合同51项通过，其27份实际输入hash再次与最终准备源一致；最终native队列合同67项另有冻结来源，两套共享模块不相加。较早的naive／ABI guard失败与其角色产物独立保留，未冒充最终源。

Windows仅交叉构建：Go exe 27,096,064 B，SHA256 `9d0660042acba41be0561c113584d8fae8bf89b1e990eafe76045e47e25eb6c8`；未注册v2的psmux exe 9,784,320 B，SHA256 `97ed6a84c4776d7276ba1521db94926cf67d84600bb4b3e0c0b2451f2a99869f`。未执行、未生成可验收新bundle/profile、未调用用户updater。编译成功不等于Windows route或资源通过。

全部已知作业终态后，任务映像路径及编译器0匹配，未追加强制清理；构建间仅沿原流程清理任务专用cargo本包缓存，未删用户／source／证据／module缓存。只保留公开fixture、源／二进制来源摘要和结构结果，不记录用户终端正文或其hash；Unix／合成／Windows构建分列。完整失败、Go JSON压缩、结构计数、各次冻结来源及构建见[证据附件](2026-12-04-terminal-paste-evidence/README.md)，静态检查另列。

最终静态检查通过：产品源码物理行数≤500；实验目录92个独立Rust文件含测试最长473行；10份相关文档1976个相对链接目标存在；catalog generated与diff whitespace一致。110份证据摘要可逐项核对，原始文本以gzip保持字节不变。静态检查不提升完整base／Windows原生／资源或发布状态。
