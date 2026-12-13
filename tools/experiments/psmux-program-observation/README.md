# ADR-0103 原生程序观察

固定输入为已交付 ADR-0098 源 ZIP SHA256 `7c716f46108788505260c7517e30bc9565f538d6a26b1004771d76ab63eb5002`，不是任意 master。原 psmux／vt100 MIT 归属及 LICENSE 保留；新增 Observer 与测试为 ASD 独立 MIT 实现。只参考公开 OSC 协议，不复用 iTerm2 GPL 实现。

Windows build.rs 必需但旧 ZIP 遗漏的 `assets/psmux.ico` 从[固定官方 commit](https://raw.githubusercontent.com/psmux/psmux/20aa1d7254ee93f64dafa059ef89341d9767470a/assets/psmux.ico)恢复，SHA256 `35919d08aa07023622e362ff86acc75eae88346c1d3e3b41fc61298ad7a6530c`。准备器同时恢复 Rust Windows inline module 路径需要的两个空目录。没有更换锁文件、依赖或绕过资源检查。

```sh
python3 tools/experiments/psmux-program-observation/prepare.py \
  --archive /isolated/psmux-source.zip --icon /isolated/psmux.ico \
  --destination /isolated/fresh-source
cargo test --manifest-path /isolated/fresh-source/psmux-alpha.1/Cargo.toml \
  -p vt100-psmux --test asd_program_observation
cargo build --manifest-path /isolated/fresh-source/psmux-alpha.1/Cargo.toml \
  --locked --offline --release --bin psmux
```

feature bit14 `program-observation-v1` 只在协商后发送以下完整 metadata；普通状态变更也唤醒 View，复制冻结仍读取 live parser 的标量观察。没有保存输出正文或再造历史。后台同 pane 格式 `#{asd_program_observation}` 输出 `ASD-OBS-1 %PANE` 后接同顺序九个十进制整数：

|字段|意义|
|---|---|
|output_seq / bell_seq|饱和真实 print/C0 输出计数／独立 BEL 计数|
|program_revision|原 parser 状态报告版本|
|program_occurrence|当前聚合状态开始的版本，重复同状态保持|
|program_state|0 unknown、1 idle、2 working、3 blocked、4 done、5 error、6 paused|
|program_source|0 无、1 OSC133、2 OSC9;4、3 OSC7501|
|program_kind|0 未指定、1 permission、2 question、3 auth；仅 blocked|
|program_incomplete|v2 为 bool；格式读取为0/1|
|output_age_ms|真实最近输出的单调时钟年龄；无输出为 u64::MAX|

OSC7501 最多8个 task、128字节 id／8层／每段32字符，4096字节控制参数；只保留 id、状态和版本，忽略消息／标题正文。聚合优先级 blocked > error > done > working > idle；并列取最近报告。clear 可清子树，新 shell prompt 清旧程序信号。没有实现 OSC7501 `?` 能力回复，也不是完整协议实现。聚合状态提醒不是可信 Agent 的逐批准 request id，不提供批准／自动输入权限。

原生进度15秒无新报告后为 unknown；后台成功读取鲜度15秒，断连不把待处理事项解决。已应用的前台状态在同一受监督且健康的 v2 连接中可跨静默保留；这不是 Agent 进程存活证明。无信号程序只能显示实际输出活动或 unknown，不能把安静当作 Agent ready。

本轮实际 RED、原生构建、真实 Agent 和发布结果见[报告](../../../docs/testing/results/2026-12-13-program-observation.md)。普通完整准备流程也注册模块和补丁；本增量准备器只接受上述准确已交付 ZIP。不得用交叉构建或合成 OSC 夹具代替真实 Agent 证据。

完整 parser lib 测试需要旧ZIP遗漏的tests-rs。先核验官方固定归档SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`，再运行 `restore_parser_tests.py --source PREPARED/psmux-alpha.1 --archive FIXED.tar.gz --destination FRESH/psmux-alpha.1`。只补缺失测试，原343份文件逐一不变、不覆盖既存ASD适配；测试副本不能冒充原生产清单。然后可执行 `cargo test --locked --offline -p vt100-psmux --lib --test asd_program_observation`。实际75+3结果另见报告。
