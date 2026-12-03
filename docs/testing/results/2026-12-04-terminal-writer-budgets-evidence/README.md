# A2 回复子系统本地证据

起点343841c；macOS darwin/amd64、Go1.27.4、Rust1.95.0。所有PTY／TCP仅使用临时HOME、空config、私有registry和合成shell；无用户内容／clipboard／实际编辑器／Windows连接。不是完整A2／v2或Windows验收。产品源、固定archive、patch和构建指纹另列，不是终端数据摘要。

- `source-manifest.json`：prepare从固定archive＋ADR-0095＋本候选patch及短模块重建，118源文件逐个匹配实际构建目录，Cargo.lock不变。`local-source-sha256.json`是Go适配／测试与本轮模块的实际源摘要。
- `view-admission-red`：A1实际backend接受第五个Go视图；`view-admission-green`及`view-release-green`验证新旧共享4视图、关闭复用、原pane与shell保留。
- `pending-admission-red`、`pending-burst-structural`、`pending-slow-sink-green`：旧探针错误要求有限dump burst必定撑满队列／EOF；实测峰值17／26／49均小于64。文件名保留当时名字，不据名字判结果。这些不是产品失败或用户freeze复现；最终探针接受健康吞吐或明确容量拒绝，并要求队列／其他client安全。
- `reply-{fair-queue,payload,line}-{red,green}`及`reply-payload-bounds-green`：逐项TDD；`reply-final-unit`最终8项：paused64／65、cancel、非阻塞FIFO、交付仍计数和capacity、客户端份额、单次send、短写／不伪造LF、5s producer wait与静默分开、8条／2ms批次。`reply-complete-unit`为较早相同范围，不能与最终相加。
- `reply-error-{red,green}`：Go固定安全拒绝／timeout／producer-ended分类、首屏与stream分支、输入撤销，不泄露任意后缀。
- `capture-chain-raw-red`：真实AUTH socket上dump-state资源拒绝之后仍执行第二条只读命令；`capture-chain-green`是服务器先修正后仍未通过的试次；其独立CLI断言同样遗漏-t，不能据此认定已实际证明CLI退出状态。原CLI仅print后成功返回的缺口来自源码检查，修正后的非零行为由最终显式目标试次验证。`capture-chain-red`的CLI参数探针未证实实际chain；`writer-all-final-green`和`capture-cli-diagnostic`则有独立CLI未指定-t的探针错误（64B、非资源错误），不是再现同一个产品缺口。最终`capture-chain-targeted-green`补明确owned目标，链停止／CLI非零／原shell实际行首输出均通过。
- `native-final-race`：最终Rust候选＋Go4个writer场景、完整compact语义（含dense真实超限）和安全拒绝子项，共10项含子项通过、0skip。输出需行首marker，避免把input echo当作shell执行。
- `writer-final-native`为较早3个writer＋compact／错误分类9项；`go-race-with-native`为新增chain前的完整Go race 2308项含子项通过、2skip。最终chain另由上项覆盖，不冒称它已在旧完整轮运行。
- `go-all`为chain前完整普通Go：2285项含子项通过、25skip（未设Rust peer／backend）；最终整轮范围另列`final-checks.json`。`go-vet`／`go-mod-verify`／`go-windows-build`是Go检查／交叉构建，无Windows执行。
- `frozen-writer-green.json`：较早A2 binary冻结copy3.020s、0B／0重复帧，rows-builds39→39，关闭cache归零、原shell保留。与最终binary指纹分开，不倒填成最终构建结果。
- `slot-cleanup-green`及`sources`：实际函数提取的poison cleanup回归，纯内存，不是原生panic／Windows。
- `writer-windows-cross-build`是one-shot修正前Windows交叉构建成功；`windows-final-build`因cargo-xwin对系统cache写权限被拒而失败，未降低门禁；最终改私有clone cache重建，其终态／摘要另列。不得把交叉构建当原生执行或可发布整包。
- `source-limits-final`／`catalog-final`通过，339设计catalog不执行产品测试。窄patch whitespace属性仅保留原上游context/removal字节，prepare另拒绝新增行的尾随空格；不豁免产品源行数或新增源空白。

失败日志原样压缩保留，未把探针错误、环境失败或早期通过改成最终通过。没有原生Windows8h／资源／整包更新回退、真实Agent／实体输入／宿主滚动条证据。STAB-018纯闲置根因保持开放。

最终`windows-final-isolated-build`确认exit0（4m58s）；`build-products.json`记录同118源成员的native与Windows产物，psmux Windows9,602,048B。`go-final-all`为2285通过／26skip，`native-final-race`10通过／0skip；`final-checks.json`明确与较早完整race覆盖差异。所有本轮作业已确认终态；没有把交叉构建当Windows执行。
