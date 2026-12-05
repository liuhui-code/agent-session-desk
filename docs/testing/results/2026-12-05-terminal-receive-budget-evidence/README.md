# Go接收预算证据

对应[报告](../2026-12-05-terminal-receive-budget.md)与ADR-0097 §4.26。69份原始条目、70个索引文件、951,861B；gzip固定mtime，`index.json`记录原始／存储摘要，`SHA256SUMS`校验归档。无程序二进制、用户终端／表单／剪贴板数据。

- 01／02／17／18：完整声明body的前置预算，原2,019,373B读入RED与严格24B header／body0 GREEN，静态结构extent断言。
- 03–12／19／20：控制满额、借用／关闭／GC、旧预算断言、格式脱敏与清零、启动历史／half-frame／kind／长度及鼠标release；07–11含fixture误用阻塞Core.Close的SIGQUIT堆栈及修正，事件只涉及精确临时net.Pipe测试进程。
- 13／14／21及`gate-codec-benchmark-final`：只读f904942基线与当前的同源码5×3 codec-only对照，最终用21；14为较早结果不替代最终源。`gate-baseline-codec-inputs`保存提取来源／摘要；不是TUI／PTY／RSS或Windows反馈测量。
- 15／16／27：当前Go与复用的冻结Rust真实互通；27补齐独立Rust view探针的显式Close和固定metadata断言。
- `gate-pre-rust-view-close-*`／`gate-pre-reader-entry-*`：两次原完整失败保留；分别是旧Close假设与held-reader启动竞争。31以显式Read进入屏障race连续20次通过；不更改产品时间或资源标准。
- 32／`gate-normal-test`／`gate-race-test`及`gate-go-check-*`：最终普通／race各2,993pass／2Windows skip，1,262顶层通过，23测试package／4无测试package；918输入前后一致、vet／module通过，不累加此前执行数量。
- `gate-native-source-reuse`：累计Rust patch／102模块逐项匹配f904942，复用其22角色与既有Win psmux构建；没有新Rust构建。`gate-windows-products`／33是最终Go主程序和三测试二进制交叉构建，未执行Windows。旧构建metadata分开保留。
- `gate-sdk-inputs`：实际Go1.27.4与本地unsafe.String合同源码摘要。只参考API合同，独立实现，不复制iTerm2源码。

在本目录运行 `shasum -a 256 -c SHA256SUMS`；例如 `gzip -dc 32-final-barrier-complete-checks.log.gz`。归档脚本的绝对临时目录仅标明当时隔离环境，复跑要用新的自有目录，不指向用户安装。生产v2保持关闭，Windows实体、完整资源／公平性／C／D未验收，未推送／发布／部署。
