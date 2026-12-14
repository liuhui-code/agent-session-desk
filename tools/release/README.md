# Windows 便携候选打包

实现合同见 [ADR-0072](../../docs/adr/0072-reproducible-windows-portable-delivery.md)。此目录供发布者使用，下载 ZIP 的用户不需要 Python 或 Go。package_windows.py 不下载依赖、不构建程序、不启动 UI，也不创建／公开 Release。

Windows 日常机离线时可显式调度 `.github/workflows/windows-portable.yml`，传入 tag、已推送完整 revision、公开静态输入分支的完整 `distribution_revision` 与该输入 ZIP 的 `distribution_sha256`。输入包仅含已验证的配套 v2 `terminal-runtime/`、许可集及 `psmux-source.zip`，不含程序、个人 data 或宿主设置。当前源码归档固定 SHA256 `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d`；runtime 还须通过实际程序生成的合同逐文件校验，Go notice 集须完全匹配实际嵌入模块。

原 windows.ps1 原生合同和完整七场景短资源门禁保持；另对实际 v2 bundle 执行 shell 输入／历史／重连与选择粘贴检查。Alpha 3 整包继续固定摘要下载，仅作隔离 v11→v12 兼容 fixture，不能再作本版 runtime 来源。workflow 只生成六附件候选，不公开 Release；静态输入以独立分支固定，保留准确提交、实际输入摘要与公开源码附件。Start.cmd 实体桌面／真实 Agent／长稳仍单列，不能通过新流程绕过 Verify 或资源失败。

1. 从干净提交分别构建 `./cmd/asd` 与 `./cmd/asd-launch`，采用 `-trimpath -buildvcs=true`、`GOOS=windows GOARCH=amd64 CGO_ENABLED=0`；保存各自 `go version -m` 输出。产品与 launcher 必须相同提交，Windows 原生执行证据另存。
2. 在 Windows 上对这个实际程序运行 `update package --program EXE --tag v0.1.0-alpha.7 --output asd-update.json`。保留原文件，不手填兼容性或为了改显示版本重建已测字节。
3. 准备与合同 runtime 哈希完全相同的三文件目录；当前为 ADR-0098／0103 的固定 v2 psmux 与 ConPTY，须从对应原生构建记录收集，不可用历史 Alpha 的不同 psmux 替代。不得从个人 Terminal 设置／data 目录制作发行包。
4. Go 许可索引 `go-modules.json` 必须与实际程序内嵌模块集合一致；包含原 Go、Rust crate、复用源和运行库许可。索引匹配不替代完整法律审计。准备[官方 Terminal x64 ZIP](https://github.com/microsoft/terminal/releases/download/v1.25.3131.0/Microsoft.WindowsTerminal_1.25.3131.0_x64.zip)，工具固定核验官方 SHA256，不接受另一个用户目录的宿主文件。
5. 在仓库根目录调用下列命令，用自己的已核验输入路径替换占位值。输出目录必须不存在，失败保留该轮目录以便核对，不覆盖重试。

```text
python3 -B tools/release/package_windows.py --program INPUT/asd-windows-amd64.exe --launcher INPUT/asd-launch.exe --contract INPUT/asd-update.json --runtime INPUT/terminal-runtime --licenses INPUT/licenses --terminal-zip INPUT/terminal.zip --source-zip INPUT/psmux-source.zip --build-info INPUT/build-info.txt --launcher-build-info INPUT/launcher-build-info.txt --output OUTPUT
```

产物为完整 ZIP、同字节独立 `asd-windows-amd64.exe`、`asd-update.json`、初始负载 `manifest.json`、修改 psmux 源码 ZIP 和 SHA256SUMS。Terminal 原始分发文件及 NOTICE 保留，只在全新包目录新增 `.portable` 和 settings；配色引用已记录的完整 iTerm 参考色表，不复制字体／历史／测试启动命令。相同输入的 ZIP 使用固定时间戳生成，不包含构建机器路径。

新目录先核对全部负载摘要，再实际执行 Start.cmd、空首开／默认新建／输入切换／重开及所有原进程清理。CLI 更新需独立验证在线拒绝、备份、入口切换、保留新数据回退与 repair；模拟 HTTP 不能冒充真实 GitHub 下载。准备包／草稿、公开发布与匿名下载核验分别留证，不覆盖旧 Release 或移动已有 tag。

本地快速工具检查：`python3 -B -m unittest discover -s tools/release -p 'test_*.py'`。完整产品与原生检查遵循仓库 AGENTS.md；本工具检查不算 Windows 接受。



公开输入分支只含固定运行库、许可证、完整源码 ZIP 与逐文件清单；不含产品程序、账号或会话数据。workflow 从固定仓库的完整提交读取 distribution-inputs.zip，继续 contents:read，不传签名链接／个人 token。输入获取和摘要校验在长门禁前执行；禁止以浮动分支名、旧 runtime 或跳过哈希代替准确输入。

本轮固定输入还携带 Go 1.27.4 标准库原文、247 个 vendor 依赖超集的 Rust notices 索引及两个本地 crate 原许可，索引保留缺失 notice 的上游 VCS 或共享来源，不声明完整法律审计。实际 v2 功能检查先用隔离 fixture 执行；成功后原 Go/native 与完整资源门禁照常运行，再构建同源产品／launcher、原生生成合同及打包，全部通过后才上传候选。
