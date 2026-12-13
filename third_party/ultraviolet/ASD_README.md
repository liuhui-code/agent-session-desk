# ASD 固定 Ultraviolet 输入修复副本

原依赖 `v0.0.0-20261008173134-6b8d4baf91b4`，MIT；没有升级版本。完整原测试与许可证保留。Source ZIP、补丁、分片工具及逐文件指纹见 ASD_SOURCE.json。

修复 Windows 输入生产者复用序列化缓冲区后的借用切片覆盖；同时使已经识别出 `ESC[<` 的SGR鼠标报文跨EscTimeout保持协议边界，最多保留64字节，过长报文丢弃至边界。没有根据 `7;10M` 等普通文本特征过滤用户输入；普通文字、粘贴、键盘编码和独立Escape沿原路径。仅裸ESC或ESC[在超时后的歧义仍遵守上游既有键盘合同，不承诺任意超长传输中断仍能猜测其来源。

不要直接编辑生成的Go文件。修改 tools/experiments/ultraviolet-input/input.patch 后，用同目录 prepare.py 对固定原始模块ZIP重新生成新目录，再核对源码。沿用既有Go AST顶层声明分片，保持原函数体／初始化顺序／平台后缀，生产文件≤500行，无source-limit豁免。ASD_SOURCE的执行标志只说明准备工具不运行产品测试；真实验证另见docs/testing/results/。

根模块不会自动执行嵌套模块的原测试，需从根执行 `go test -race github.com/charmbracelet/ultraviolet/...`，使用实际父依赖图；Bubble Tea原测试继续由tools/ci/test_fixed_tea.py执行。Windows实际执行与本机回放分开记账。
