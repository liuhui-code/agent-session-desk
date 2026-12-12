# 内部格式刷新预算证据

[index.json](index.json)保存每个gzip及原始文件的大小／SHA256；`.gz`是完整原始日志／结构／复跑脚本。没有用户终端／表单／输入／认证／签名URL正文。公开合成命令与计数路径见测试源码，不启动用户Agent或外部编辑器。

- `01–12`原Main cache等锁RED／try-lock GREEN及180045B命令键RED。
- `13–19`共享worker／typed结果与旧TTL/render语义；`15`误匹配同型字段的编译错误保留，修正只选format_job。
- `20–28`64个过期键永久拒绝新命令的RED／GREEN；`27`上一轮正常runtime实际3个并行helper，非fault。
- `29–39`禁用owner池外80B分配RED／零分配GREEN；`35`初步debug候选的双pane／200行输出／两个700ms helper与前台公平性，不是正式release或Windows。
- `40–49`晚结果／Run／额度持有／前台保留／完整stdout限额／期限及原7+9行为；两个早期release仅作阶段证据，最终产物以67为准。
- `50/59`首次完整Rust4913／101／1，保留6项新增失败；`52–60`暖池逐项确定RED、满池仍等于32MiB和native payload相对基线的修正，未重置counter／改上限／忽略断言。
- `62–69/72/78/90-*`fresh源码、cfg(test) fixture差异、最终固定产物、完整Rust4919／95／1逐名对照，以及准确源的Cargo fresh／摘要复验。最终normal没有fault hook。
- `70–79/84–85`Go／race／vet／模块／500行／catalog设计结构／准备器，实际native135、兼容9、显式backend78及普通拒绝边界；Windows release／测试程序no-run不等于Windows执行。
- `92/93`准确干净代码提交a19ace2c、八Go Windows交叉构建与buildinfo、14份本地复验材料；不当默认便携包或Windows升级回退。
- `80–86/69-private-image-audit`同条件静默资源门槛、真实停读TCP、实际Go本地form／受控慢sink及精确image只读审计；OS RSS并非0，不当实体宿主反馈。

复跑脚本在同名gzip内，输入均为固定SHA、offline/locked或禁网Go缓存。`run_tests.py`须等Cargo终态后再读artifact，使用RUST_TEST_THREADS=1；`quiescent_baseline`只在cfg(test)匹配真实server的永久worker，不是产品重置。native脚本只使用私有fixture，无fault／中间debug／最终release严格分开。普通默认、Windows完整升级回退、真实交互与8小时闲置仍待ADR-0097门槛。
