# 2026-12-13：后台末帧上限改为十份

关联 ADR-0110、FL-015／FL-018、TC-DEFER-002。用户明确要求“缓存上限改成10个”。本轮基线为 `c2194ebc2ff1656665a6edb29288cf303366b7b5`，本轮实现与本报告一同提交，未推送或发布。

## 改动与边界

`workspaceSnapshotLimit` 从 4 改为 10，当前工作区画面另算；512 KiB 总保守计费不变，先达到数量或字节上限即淘汰。保留原身份校验、先取目标再保存原活动画面、只读末帧与单活动连接。复制／搜索状态、超界画面仍不缓存；重连仍存在，不能据此声称十个任意尺寸画面都保留或无连接等待。

## RED → GREEN

先加入十一会话循环测试，原实现在首次回到 A 时失败：`cycle 0 evicted incoming original first before lookup`。再加入十份缓存与最近使用顺序测试，原实现第五份即失败：`after 5 screens: retained 4, want 5`。随后仅修改生产数量常量及注释。

定向五项回归通过：十一会话三轮回切、原五会话循环、十份后台末帧的满额／超额淘汰及刷新去重、原容量／身份拒绝与只读回切。十一会话测试同时确认旧帧没有 live cursor 或新连接输入权限。两个新增测试另以 `go test -race ... -count=10` 通过，共二十次顶层执行。

## 检查与限制

环境为 macOS amd64，Go 1.27.4。完整普通测试与 race 的首次沙箱运行均遇回环监听拒绝：backend 握手测试 `bind: operation not permitted`，updater 的 httptest 同样不能 bind 并 panic；保留原日志，不修改产品或断言来绕过。

允许本机回环监听后，`go test -json ./...` 与 `go test -race -json ./...` 均 exit 0，各 3,059 项含子测试通过／243 项条件跳过，顶层 1,312 通过／186 跳过，24 包通过／5 包无测试。跳过不充作产品通过；完整结果见证据摘要。`go vet ./...`、`go mod verify`、500 物理行门禁、gofmt 与 `git diff --check` 通过。测试目录 TC-DEFER-002 增加 11／12 会话与数量／容量边界，派生文档已重生，`check --generated` 通过；339 项仍 designed/not_run。

证据在 [2026-12-13-ten-screen-cache-evidence](2026-12-13-ten-screen-cache-evidence/)，包括原始完整 Go JSON 日志压缩件、RED 摘录、定向 race、执行摘要和源码摘要。此小改动由 Codex 完成，未作 DeepSeek 委派。没有运行 Windows 原生／桌面测试、更新日常安装或发布新包；不提升资源预算、完整体验或发布接受。
