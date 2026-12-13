# 默认 v2：源码、Windows 原生与真实点击证据

主报告：[实际结果与失败边界](../2026-12-13-default-v2-windows-click.md)。实现为干净提交 `ea5aab0e`，无构建 tag；两份 PNG 均为已检查的自有窗口内部原始截图。桌面结果是部分通过／总体未通过，不能由原生模型通过数改成全绿。

`index.json` 校验 160 份 gzip 文本与两份 PNG。路径／BOM 规范化后的公开文本摘要和原始摘要分列，不将脱敏副本冒称原始字节。没有数据库、registry、密钥、程序运行包或个人终端内容。其余桌面边界截图和带账户路径的原生 PowerShell 图没有公开。图片未编辑或重画。

- `local--default-red/green`：普通默认的 RED→GREEN；`local--checks`、普通/race/vet/modules、profile、源码长度及 catalog 为不同证据。
- `local--unit-toolchain-scan-failed`、`source-limits-toolchain-failed`：工具目录放置问题的失败，未当产品测试。
- `windows--native--ui`：缺随包 JSON fixture 的首轮失败；`windows--native-ui2`：同 EXE、12 份公开 fixture 后的复验，不抹除失败或合计重复套件。
- `windows--desktop*`：十段连续控制器的全部结果（含失败）、按段编号捕获的文本、独立原身份和动作。阶段 4 为可见单击 checkpoint，其余末状态仍是 failed；阶段 10 已完成重开输入，但结束于退出码观察未确认。
- `windows--cleanup-products`、`local--tasks-cleanup`：两个原 shell 各一次显式 stop，产品／宿主零强制结束，准确私有映像残留 0，19 个准确任务 absent。不是全机／完整生命周期成本证明。
- `prior-idle8h`：旧验收构建的 8h 最终结果，不属于新构建重跑；`drivers` 保留驱动错误和最后修正，不是推荐通用桌面自动化框架。

只读复核，不运行产品／Windows 流程：

```sh
python3 -B docs/testing/results/2026-12-13-default-v2-windows-click-evidence/verify.py
```

- `windows--user-demo-ready` 与 `drivers--prepare/invoke-user-demo`：用户要求自己测试后新增的独立桌面入口；程序/runtime 不变，全新 namespace，没有启动或复制测试数据。
