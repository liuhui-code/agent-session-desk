# 行增量独立组装证据

对应[报告](../2026-12-05-terminal-line-image-assembly.md)，基线37c40e6f。40份gzip原文及index共517,489B，SHA256SUMS保留压缩摘要，index另存原文字节／摘要，归档时逐份解压校验。公开合成帧／结构／指纹，不含用户会话或剪贴板。

普通／race各3100 pass、2个Windows条件skip，964个Go/module输入、34个冻结native角色前后相同。原runner随后vet因旧临时标准库／env文件缺失退出1，保留原日志；恢复相同官方固定SDK后，vet／module verify／专项race分别通过，结果单列20，不改原失败为绿。after清单是显式补核对。

初始未用import、真实缺少API的RED、链接预算和掩码激活RED分别保留。官方SDK短跳转／慢流超时／有界分段及完整摘要有结构记录；SDK归档、分段和原始HTTP头不入库。5个旧工具与新SDK摘要匹配，文件消失原因未知，不据mtime猜清理来源。

500×200／1001次owner退休是合成数据层验证，不是后端实际delta流量、RSS或Windows体验。Rust源及冻结产物复用37c40e6f，本轮没有重新编译它们。精确27个native映像只读审计0匹配，不是完整OS／Windows清理验收。

真实delta发送／主接收状态机／有限resync／Connection／UI尚未接通，默认入口和能力公布保持关闭。无推送或发布。
