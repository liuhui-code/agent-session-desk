# ADR-0097 A2 producer拒绝槽证据

本轮只创建自有POSIX PTY／私有注册表和回环连接，Windows离线。原始完整运行结果压缩为gzip（mtime=0）；只将自有loopback临时地址脱敏，失败试次保留，不采用户终端正文、输入或剪贴板。源码／产物摘要只用于构建身份，不对终端数据计算hash。

`manifest.json`给出各附件的大小／SHA256；`test-summary.json`分开列完整ordinary／race、最终严格LF观察器定向复验及此前RED。全量在观察器补强前完成，最终只改Go测试夹具，Rust产品候选和Go产品源不变。不能将新单项补记为旧全量执行。

主要材料：

- `slot-red-visible.log.gz`：实际槽函数好帧覆盖拒绝，exit101。`slot-red.log.gz`为使用未消费字段的错误探针绿结果，不作为正确证据。
- `native-close-red-isolated.jsonl.gz`：旧实际writer四条拒绝仍无EOF、3秒期限失败。`native-close-red.jsonl.gz`是沙箱内创建夹具即超时，不能当产品RED。
- `observer-boundary-red.jsonl.gz`：默认Scanner接受无LF末记录的探针缺陷；`native-final-strict.jsonl.gz`为严格LF后最终三项race通过。
- `slot-final.log.gz`／`slot-final-sources.json`：实际注册／push／注销提取代码及真实parser／cache／pool，4项通过，含1000快照与混合表示、一次wake、poison释放。
- `memory-green.log.gz`／`memory-sources.json`：132成员prepared候选的纯内存42项合同，固定依赖、locked offline、串行执行。
- `source-manifest.json`／`source-equality.json`：固定archive、累计patch及短模块的文件集合与hash完全一致，Cargo.lock未改；上游大文件以MIT补丁复现。
- `go-all.jsonl.gz`／`go-race.jsonl.gz`：各2312项含子项pass、2项Windows条件skip、process exit0；不是Windows运行。
- `build-artifacts.json`及构建日志：native、Windows MSVC psmux和Go Windows交叉构建，不包含二进制、runtime profile或用户数据。

复现须使用全新输出目录，不能覆盖用户runtime：先按[候选README](../../../../tools/experiments/psmux-transport-v2/README.md)执行prepare，再用其实际源运行`check_slot_cleanup.py`与`check_memory.py`。原生后端回归设置`ASD_WRITER_BACKEND`为该隔离构建后运行`go test -race ./internal/terminal -run '^TestWriter(Backend|RawObserver)' -count=1`；四视图／短查询和失败拒绝等其他合同沿已有writer测试。Windows实体、完整bundle、资源预算和8小时闲置未执行；完整目标仍开放，见[本轮报告](../2026-12-04-terminal-failure-slots.md)。
