# Connection／程序鼠标候选原始证据

配套[执行报告](../2026-12-05-terminal-connection-and-mouse.md)及[ADR-0097](../../../adr/0097-bounded-terminal-transport-and-independent-health.md)。本地基线886e811，未推送／发布；正常v2未注册。Windows只交叉构建，没有实机执行。

- 806份原始项以gzip／原文归档，808份存储文件列于SHA256SUMS，合计6,236,481 B；全部逐项解压、长度、原始SHA256及存储SHA256验证通过。
- source-trees.json保留72份不可变prepared树及181份内容寻址的不同变更源码；完整源manifest标识未重复存储的固定compact基线。ZIP SHA256为536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767。
- gate-verified-source-audit.json.gz逐项核对最终20个实际source/build角色、99个owned模块；gate-verified-go-before/after.json.gz核对887份Go／模块输入相同。124份自有Rust及产品源物理行限制分别检查。
- 普通／race各2913 pass、2 Windows条件skip；首轮旧未知位测试失败、API／fixture编译错误、cache／loopback权限失败均保留。三项专门原生回归、69输入合同、105原队列合同、独立API／deadline替身及原生执行范围分别命名，不相加为Windows通过。
- 第一次归档遇到可变patch生成工作树沿用旧manifest，记录archive-initial-failure.json.gz；该workspace没有作为固定build源。最终20份源／产物audit保持通过，candidate.patch及生成脚本保留provenance。
- intermediate指纹及早期构建只是中间版本；以verified-source／verified3-*角色和最终Go源指纹为准。没有可执行payload；ELF、Mach-O、PE文件头检查通过。目录只含公开合成输入／画面、结构计数、源码、许可与日志，没有用户终端正文、表单、凭据或运行数据库。

控制台API替身不等于Windows调用；quota token不等于OS heap／RSS；write完成不等于Agent读取或宿主显示。copy／host、全局资源公平性、自动同步／delta和Windows门禁仍按主报告保留。
