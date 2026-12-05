# 本地copy与host投递策略证据

对应[报告](../2026-12-05-terminal-copy-policy.md)，基线d61e7cd4。52份gzip原文与index共588,860B，SHA256SUMS保留压缩摘要、index保留原文字节／摘要，归档时逐一解压验证。公开合成文本／结构元数据／指纹，不含用户会话或真实剪贴板。

完整重验普通／race各3049 pass、2个Windows专用skip；951个Go/module输入和32个冻结native角色前后相同。首次磁盘满导致的失败JSONL和before清单单列failed前缀；默认sandbox loopback拒绝与探针错误也保留，不能算产品RED或静默删除。

仅清理无冻结角色引用的可再生native debug cache；源码、冻结产物、日志、Windows target/xwin cache保留。只读精确映像审计0匹配不代表完整OS身份或Windows清理证据。Windows只有交叉构建；正常v2和1024/2048仍关闭。
