# 真实复制指针阶段证据

对应[报告](../2026-12-05-terminal-copy-pointer.md)，基线98d3d40。61份gzip原文与index共552,624B，SHA256SUMS逐文件校验；index同时保留解压后摘要。无终端正文／真实剪贴板／用户会话数据；压力日志仅结构元数据。

普通与race各3023 pass、2个Windows专用skip。37日志最后是探针收尾拼写错误，四项Go检查已完成；finish_checks单独核实940源码／30冻结native角色，不改写原日志。Windows产物只有交叉构建证据。正常runtime1024与默认v2仍关闭。
