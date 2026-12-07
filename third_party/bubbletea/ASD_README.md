# ASD 固定 Bubble Tea 副本

上游 v2.1.2，MIT，版本和许可证不变。不要直接编辑生成的 Go 文件；修改 `tools/experiments/tea-output-isolation/output.patch` 后用同目录 `prepare.py` 在新目录准备并核对 `ASD_SOURCE.json`。Go AST 顶层声明分片保持初始化文件顺序、平台后缀、构建约束、函数体及原测试，生产文件≤500行，不使用 source-limit 豁免。

补丁释放原 Write 期间的状态／Raw 准入锁，原 Write 仍同步且由唯一渲染循环执行，不报告提前完成。Raw 待写容量512KiB；满额显式终止，按键／PTY输入不是 Raw。写失败或短写保留首因，不重放副作用；正常退出继续排空已接受查询，原始物理调用未返回前不退休。Windows原生终端恢复／实体慢宿主仍待验证。

根模块测试不包含嵌套模块的原测试；必须另外使用父模块依赖图及原 dev 测试依赖运行本模块完整测试，不能只用交叉构建代替。实际证据见 ADR-0097 §6.5 及对应报告。
