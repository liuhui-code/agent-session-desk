# Windows v2 原生测试证据

主报告：[Windows执行记录](../2026-12-12-windows-terminal-v2.md)。ZIP未归档进仓库；manifest保留9个已上传测试文件的摘要和源码角色。gzip仅含本轮私有合成fixture／结果，不含TEMP、registry认证文件、用户终端或配置。

`index.json`区分原文件SHA256和去除测试账户路径后的公开文本摘要。首次`native`有4顶层pass、1顶层fail；fail事件另包含package失败，不能当两项产品失败。smoke为实际Windows 10s，不代替8h或桌面交互。

初版驱动把空`$images`送入pipeline，因无对象未生成remaining-images.json；原summary实际记录count=0。下载8份结果成功、两份不存在按失败保留，不补造旧时间点的数组。后续驱动使用显式InputObject保存空数组，新的观察不回填原始缺失文件。
