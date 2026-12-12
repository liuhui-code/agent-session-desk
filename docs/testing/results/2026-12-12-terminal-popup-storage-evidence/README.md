# Native popup／overlay 本地证据

对应[结果记录](../2026-12-12-terminal-popup-storage.md)、ADR-0097 §6.32，产品源提交 `164e344240c1e98d424673785b57b88cbfc24f07`。不包含runtime二进制、用户终端正文或真实Windows验收。默认v2没有启用；未推送、发布或部署。

`index.json`逐项记录gzip及解压raw的大小／SHA256。解压须写入**新的隔离目录**，原脚本中的repo／toolchain／固定source路径依实际位置替换；不要覆盖现有source树或指向用户registry。Go 1.27.4、Rust1.95和固定源码／MIT／lock及来源摘要沿主记录；所有实际Unix PTY均使用私有HOME、registry和公开输出。

- `01/02` 原文本生存期及低pool RED，`03/04` 初版GREEN，`05/06` 九项合同；`07/08` 原Main popup持锁／menu转义RED，`09` fixture缺字段编译失败，`10/11` 最终18 popup与相邻回归。`11/12`中的125是零测试filter拒绝，`13/14`提供正确名称及94项有效结果。
- `15-*.patch`在前轮固定生产源上重建6个阶段；`15` manifest保留阶段摘要，`16`对每个Rust源码逐字节核验重放。先按前轮源码manifest准备全新树，再应用对应差异，恢复相同固定upstream测试并运行`phase.py`／`run_tests.py`；不要用最终模块去解释旧RED。
- `23/24/67`最终native／Windows release构建和摘要，`32/33`完整Rust及95个逐名基线失败对照。`62/87–91`重新prepare及fresh artifact／source一致性，owned Rust模块均≤500行；上游既有长文件不冒充短模块。
- `60/61/63–66`早期Go fixture失败／单遍结果不计最终验收；这些草稿未全部冻结。`79`保留默认line editor的反例、无popup新旧runtime、raw byte及直接OS PTY对照。原直接PTY没固定窗口的记录不作为同尺寸对照；`window120`才是120×32、持续排空输出版本。只记录计数／boolean／SHA256，未采集终端正文；未声称确定termios syscall根因。
- `73`首次27项集合：原26项三遍159 pass、新popup3 fail；`78`早期race不能覆盖该失败。最终`93-native-final`为28项三遍165 pass；`95`最终popup／raw race6 pass。`96-final-*.go`与产品提交源码相同；`99`明确早期`79`Go文件角色，不能因文件名含final就当最终验收源。
- 最终popup计数oracle的**私有shell关闭line editor**，不改产品或用户配置；模态拒绝20项、恢复20项及实际计数／scope分开核对。raw reader另验20×123B＋13B＝2473B与SHA256、原Scope。默认编辑器burst的旧／新runtime与直接PTY差额单列，不把written当作shell接受、不加盲目投递sleep或重发。
- `70`普通／race因sandbox本机TCP bind各一项失败；`71/72`是中间源码检查。最终`94`普通／race各2940 pass／242显式环境skip，vet、mod、source limits、catalog339与prepare12通过。环境准入修正后的实际执行不是fake替代。
- `74/75`旧／新Go与runtime兼容9、显式profile78；`76/77`Windows Main及portable-pty子库**仅no-run交叉构建**。
- `80–82`所有owned构建／功能任务结束后的原五轮资源，`83/86/97`正常／100ms sink各五轮真实Tea输出预算；不是物理显示或Windows Terminal滚动条验收。`69`只审计13条确切private executable路径，0匹配，不是完整shell／子进程树审计。
- `92`8个干净Windows Go程序的buildinfo／摘要，`93-local-materials`核对14材料／332-member源ZIP与许可；`98`记录该产品commit的clean及ordinary默认false。材料不代表已可发布portable，也不证明Windows升级回退或实体输入通过。

复跑主要入口：`prepare.py` → `prepare_upstream_tests.py --adapt-for-asd` → `phase.py`相同offline/locked编译 → `run_tests.py`＋`compare_rust.py`；final runtime还需`prepare_candidate_runtime.py`，不能拿未注册的实验或fault binary代替。Go真实native场景设置`ASD_POPUP_CAPTURE_BACKEND`等独立变量到最终无fault runtime，执行`run_native_first.py`；`run_compat.py`需要前轮固定客户端与旧runtime。资源和host检查须等所有owned编译／其他功能任务结束再顺序运行，保留原8／16MiB与时延帽，不复跑挑优。

Windows整包安装／升级／回退、真实shell／Agent键鼠／剪贴板、慢宿主及8小时普通shell闲置均未执行。长期native生产端／console等本地差额以主记录及ADR为准。
