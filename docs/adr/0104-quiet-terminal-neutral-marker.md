# ADR-0104：正常静默终端显示空闲圆点

日期：2026-12-13。状态：接受／已实现并通过Windows回归，原demo入口已交付。关联 FL-002/012/018/020、FR-02/11/14；按用户“空闲应为圆点而不是问号”的纠正，补充并替代 [ADR-0103](0103-native-program-observation.md)第2、6项中将无显式程序状态的正常静默一律画为问号的显示规则。

## 决定

已收到鲜活、完整的原生观察且没有显式程序状态时，沿用真实输出年龄：三秒内有输出显示活动旋转，之后显示现有空闲圆点。较宽侧栏分别标 `output`／`quiet`。圆点仅说明终端近期安静；原始程序 State仍为unknown，不产生Agent ready、完成、投递、批准或问题解决证据。

显式working跨静默继续旋转，blocked/error维持原提醒，显式idle/done仍用原圆点。缺能力、失联、过期、不完整观察保留问号，不用静默消除待处理事项。所有显示文字与标记仍由design tokens管理，协议、runtime、数据库和原生输入不变。

## 验证与交付

先用健康静默State0的模型回归复现问号RED，GREEN覆盖新输出、静默、明确working以及缺失／过期／不完整观察。Windows实际普通PowerShell不安装prompt hooks、不注入OSC状态，验证输出→静默圆点→新输出旋转→圆点，并保留原Session/Run。完整Go/race/vet/mod/source/catalog及Windows UI结果分别记录。

runtime仍为ADR-0103固定1b9758…，可在同一runtime契约下旁置新程序后切换入口；不停止用户Run，不在仍运行旧UI时冒充已经热更新。当前实现／失败／复验及demo状态见[实际报告](../testing/results/2026-12-13-quiet-dot.md)。
