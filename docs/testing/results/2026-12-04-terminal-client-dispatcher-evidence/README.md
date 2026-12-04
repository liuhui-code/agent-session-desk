# Go dispatcher：结构证据

基线37bd6d7。仅自有Unix shell、冻结原psmux及公开合成peer；无Windows连接、用户会话／安装、剪贴板或原始用户终端内容。源码／产物SHA是构建证据，不是终端正文摘要。

`concurrent-red/green`对应旧Go串行锁／新独立控制；`health-interface-red`仅新API编译RED。自动idle首次失败与诊断保留，原因是自动owner提前出队释放，后续final-green才为通过。`peer-supervisor-and-fragments`分别记录20s两次失联与半view中控制返回；`early-result-deadline`保留5s误重设及6s GREEN。

`write-owner`是单元生命周期；`api-write-fence`使用受控Conn使匹配回应早于原Write返回，先RED后GREEN。`finished-write-stall`、`view-write-clock`及`independent-write-clock-green`证明只收到好回应／view不能遮住原writer5s停滞。同tick和未发送请求的状态回归另列，不能替代native证据。decoder close先编译RED再GREEN，持有buffer／引用与OS资源分别判断。

最终all／race、冻结Go输入、已有四角色backend及Go Windows产物摘要分别归档；不重复声称重建Rust或执行Windows。日志gzip mtime=0，大小／SHA清单核对，端口脱敏、不输出凭据／签名URL／正文。保留失败，不将设计目录工具当产品执行。

完整范围及剩余A～D门禁见[报告](../2026-12-04-terminal-client-dispatcher.md)。

最终普通／race各2664项通过、2项Windows条件skip，23包通过／4包无测试；785份Go输入前后冻结不变。Go Windows交叉构建主程序27,095,040字节，摘要见go-build-product.json，后端沿backend-reuse.json逐项复核。49份归档共543,279字节，大小／SHA和gzip完整性独立核对通过，敏感模式无命中；清单不含自身和本README。中间态小源片段不等于可独立drop-in重放的整树，最终行为证据始终是冻结当前树的全量回归。
