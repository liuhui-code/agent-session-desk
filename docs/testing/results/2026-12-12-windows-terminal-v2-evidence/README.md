# Windows v2 原生测试证据

主报告：[Windows执行记录](../2026-12-12-windows-terminal-v2.md)。ZIP未归档进仓库；manifest保留9个已上传测试文件的摘要和源码角色。gzip仅含本轮私有合成fixture／结果，不含TEMP、registry认证文件、用户终端或配置。

`index.json`校验gzip与解压后的公开文本摘要；UTF-8文字中的测试账户路径已替换。最初归档的原文件摘要与后续公开摘要规则分开，不将脱敏文件冒称原始字节。首次`native`有4顶层pass、1顶层fail；fail事件另包含package失败，不能当两项产品失败。smoke为实际Windows 10s，不代替8h或桌面交互。

初版驱动把空`$images`送入pipeline，因无对象未生成remaining-images.json；原summary实际记录count=0。下载8份结果成功、两份不存在按失败保留，不补造旧时间点的数组。后续驱动使用显式InputObject保存空数组，新的观察不回填原始缺失文件。


`native2`为相同五项／六个子测试的GREEN，产品及runtime与首轮同摘要，只有测试助手／驱动更改。`06`是未执行的CMD过长错误，`07`是已核摘要的新文件解包，二者不是产品失败。`09/10/12/13/14/15`为8h请求、启动后只读状态／原shell身份／DLL观察；它们不是8h最终结果。source角色与修复包digest分别见round2-manifest、fixed-test-buildinfo及repair-archive。

8h任务仍运行，先只读查看现有状态；不要再次创建任务、重放输入、覆写原始身份或清理活动目录。完成后再取最终summary及JSONL、核对原身份与清理并移除本次确切任务。
