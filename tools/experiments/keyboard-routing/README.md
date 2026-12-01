# 固定源码的按键编码探针

本目录用于诊断，不是产品输入修复。仅依赖本机 Python 3 和 rustc；不下载、不启动 Agent、psmux 或 Windows 程序，不访问控制台或用户数据。

输入为 Alpha 3 已发布 `psmux-source.zip`，固定 SHA256：
`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。
下载来源与产品版本见[排查报告](../../../docs/testing/results/2026-12-01-keyboard-routing-diagnosis.md)。脚本拒绝其他归档，逐字提取七个纯函数及四个常量，并记录成员、函数、生成文件摘要和原始行号；不会改写产品或后端。

```sh
python3 -B tools/experiments/keyboard-routing/extract_and_probe.py \
  --archive /path/to/psmux-source.zip --output /tmp/asd-key-probe-new
```

output 必须不存在，保留每次运行的独立证据。查看 `provenance.json`、`build.txt`、`result.txt` 和 `probe.rs`。`--cfg windows` 只选择这些纯函数的 Windows 编码分支，生成的仍是当前宿主可执行文件；**没有编译或执行 Windows API，也没有证明 ConPTY 的处理结果**。Ctrl+Shift+C 测试仅复写服务端第三字符选择表达式，不能冒充完整服务端循环执行。

上游函数为 MIT，来源固定到公开源码成员，版权见 [psmux LICENSE](../../../third_party/psmux/LICENSE)。提取器按固定源码的平衡大括号工作，不是通用 Rust 解析器；更换源码须重新核对，禁止跳过摘要检查。应用 UI、控制连接与固定 Ultraviolet 解码器另有 Go 测试；三种证据各自覆盖不同边界。
