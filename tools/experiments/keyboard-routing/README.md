# 固定源码的按键编码探针

本目录用于诊断，不是产品输入修复。仅依赖本机 Python 3 和 rustc；不下载、不启动 Agent、psmux 或 Windows 程序，不访问控制台或用户数据。

输入为 Alpha 3 已发布 `psmux-source.zip`，固定 SHA256：
`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。
下载来源与产品版本见[排查报告](../../../docs/testing/results/2026-12-01-keyboard-routing-diagnosis.md)。脚本拒绝其他归档，逐字提取十个函数、纯 proc_tree 模块及四个常量，另核对两条 SendKeys 分发字面量，并记录成员、函数、生成文件摘要和原始行号；不会改写产品或后端。

```sh
python3 -B tools/experiments/keyboard-routing/extract_and_probe.py \
  --archive /path/to/psmux-source.zip --output /tmp/asd-key-probe-new \
  --check-fixture internal/ui/testdata/psmux-key-encodings.json
```

output 必须不存在，保留每次运行的独立证据。查看 `provenance.json`、`build.txt`、`result.txt`、`probe.rs` 和 `encodings.json`。`--check-fixture` 比对 Go 回归使用的编码夹具，差异时拒绝通过。`--cfg windows` 只选择这些纯函数的 Windows 编码分支，生成的仍是当前宿主可执行文件；**没有编译或执行 Windows API，也没有证明 ConPTY 的处理结果**。pane 写函数逐字保留，但模式／扫描码／日志接口由 probe_environment.rs.txt 提供 double，扫描码 15 是合成参考；进程树来自合成 PID／创建时间，不是本机采样。Ctrl+Shift+C 测试仅复写服务端第三字符选择表达式，不能冒充完整服务端循环执行。

上游函数为 MIT，来源固定到公开源码成员，版权见 [psmux LICENSE](../../../third_party/psmux/LICENSE)。提取器按固定源码的平衡大括号工作，不是通用 Rust 解析器；更换源码须重新核对，禁止跳过摘要检查。应用 UI、控制连接与固定 Ultraviolet 解码器另有 Go 测试；三种证据各自覆盖不同边界。

ADR-0082 新增 `probe_control_handlers.py --archive ARCHIVE --output NEW_DIR`：逐字提取 plural Ctrl／Space／Alt 与 single Ctrl+Shift 字母／Space 的原 match arms，另提取 copy cancel arm、Ctrl 映射和 DECCKM 函数；复查每段成员摘要／行号／片段摘要。其宿主 wrapper 使用原 `cfg(not(windows))` 字节分支，**不执行或编译检查 Windows API 分支**；只测试所选 arms，非完整 server／parser／copy loop。结果不得与原探针或 Go 回归相加为 Windows 端到端通过。运行时保持原 MIT 许可，失败目录也不覆盖。

2026-12-02：`probe_paste.py --input-rs 固定input.rs --output 新目录` 校验已发布成员 SHA 后逐字提取 `choose_paste_route` 和 `write_paste_parts`，在宿主执行 72 组 route 输入及包装/跨分片 CRLF。测试不是 Windows/ConPTY/Agent 接受，不执行 Clipboard 或 injection API；遵循原 MIT 许可。结果见[报告](../../../docs/testing/results/2026-12-02-input-inline-regressions.md)。
