# 默认窗格列表公平性原始证据

每个`.gz`保存对应原文件的完整内容；[index.json](index.json)列出原始／gzip大小和两层SHA256。没有用户终端正文、原始输入、认证、签名URL或外部编辑器调用；公开合成内容见测试源码。产物本身只在本地build／私有tmp，仓库只保存结构、源码／产物摘要和日志。

- `01–02`固定旧产品的真实双pane／900ms parser锁／Main入口RED。
- `03–06/11`来源owner及目标history RED；保留首次sandbox listener拒绝，`11`才是实际history业务RED。
- `07–13`最小worker接入及三个真实GREEN；`14`补CLI后发现exit0的RED。
- `15–27`完整CLI／CONTROL修复、真实回归与受控peer；`18`测试字段名编译失败、`26`过早读取artifact观察脚本错误均保留，不能算产品结果。
- `28–36/49/90-*`fresh源码逐项等价、cfg(test)修正、Cargo fresh验证、最终manifest／产物摘要；normal与fault严格分开，固定MIT上游与lock不变。
- `31/37`完整Rust与固定上一轮95失败逐名对照；4911／95／1，不是全绿。
- `40–48/55–59`Go／race／vet／模块／catalog／500行／准备器、真实native正常回归、新旧runtime／Go兼容、显式profile／普通拒绝边界、Windows release与no-run；不冒称Windows执行。
- `50–54/60/69`无其他本轮自有构建／测试竞争的原资源门槛、受控host慢sink、无fault压力负控和精确private image只读审计。
- `92/93`准确干净代码提交cf772f1a的八Go交叉构建、buildinfo与14份本地复验材料；ordinary默认仍关闭，不是普通默认便携包／Windows升级回退。
- `run_*.py`、`freeze.py`、`verify_source.py`、`summarize_resources.py`、`windows_unit.py`保存准确命令和统计方式。run_tests先等待Cargo build-finished／terminal后再冻存；Go工具链／module cache及Rust offline/locked输入路径在结构日志内。

复跑生产路径使用`sealed-bin/release/psmux`；压力使用`sealed-fault-bin/psmux`并显式设置`ASD_DEFAULT_LISTING_BACKEND`，不得将fault放进bundle。准备器指令见仓库工具README；全部路径都要求fresh、隔离、逐项SHA符合。不要连接日常Windows或现有用户会话。Windows整包升级回退、真实交互与8小时闲置仍待原门槛。
