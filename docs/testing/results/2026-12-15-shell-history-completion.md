# 2026-12-15：普通 PowerShell 历史建议与补全

依据 [ADR-0113](../../adr/0113-native-shell-history-completion.md)，关联 FL-001／FL-002／FL-018、FR-01／FR-02／FR-11。基线 main `d5cb72da`；本报告随实现提交入库，可按 ADR 文件 Git log 定位完整提交。当前 macOS、Go 1.27.4 darwin/amd64；测试 PowerShell 7.5.4 仅放隔离工具目录，不安装系统配置。

## 实现范围

新建普通 Windows PowerShell／pwsh 在首次输入前加载原样固定的 PSReadLine 2.4.5，配置 History、InlineView、RightArrow ForwardChar、Tab MenuComplete、Ctrl+R ReverseSearchHistory 和 ↑↓ 前缀历史。候选计算、编辑、历史保存／过滤仍由 shell 执行；应用不抓按键拼历史、不另存命令、不自动 Enter。直接 Agent CLI、其他 shell、复杂自定义脚本启动与 ASD_SHELL_COMPLETION=0 排除。

Manager 保存用户原始 resolved Launch，仅给实际 Start 派生一次 bootstrap。版本缓存采用原包 SHA256 和全成员校验，临时目录完整发布、并发校验胜者，不覆盖已修改文件或跟随模块链接。签名块原样保留，本轮没有 Windows Authenticode 验证结论。Go 模块／psmux runtime pin／数据库和 UI 格式未变化；包与 bridge BSD 归属在复用清单和第三方许可内。

## RED、诊断与修复

- 缓存与参数转换各先用未实现骨架运行失败用例，分别留 `bundle-red.txt.gz`／`args-red.txt.gz`；随后验证并发发布、缓存被改拒绝、链接拒绝、Agent 无缓存副作用、UTF-16／中文／emoji／长度与原首命令精确保留。
- 原直接 Import 在真实 PowerShell 中出现同名 Get-PSReadLineKeyHandler cmdlet 冲突，随后配置仍是旧版本。改为仅在新 shell 内移除旧模块再导入。
- 移除后，查询的 Version／选项已是 2.4.5，但真实 Tab 仍执行旧读行器行为；早期 GetBufferState 夹具也未进入配置给新类型的回调。根因是 PowerShell 保留旧类型名绑定。采用从实际导入 cmdlet 程序集取得 ReadLine 的原生桥接后，真实行内建议、Tab 菜单和历史搜索通过。
- 早期 fixture 在首次 ReadLine 前调用 AddToHistory 遇到 null 状态，改为真实输入执行一条纯合成命令来建立历史，不把静态预置当真实历史。后续移除额外的编辑缓冲回调，改以独立文件观察是否执行、是否仅执行一次。
- Esc 与 Ctrl+C 紧接在一个 VT 字节批次会被解析为组合键；取消夹具改为独立发送／观察后继续按键，不修改产品终端编码。首次失败材料保留。
- Git 首次暂存规范化了原始 CRLF 诊断文本；最终全部诊断文本以无损 gzip 保存并核验 Git blob。单独可读许可证仅规范化换行／行尾空白，原包 License.txt 与签名字节未改。
- 本机磁盘一度不足，仅清理旧验证目录里可重建的 Go build cache。PowerShell 测试 runtime 移到临时工具目录，避免其上游大 Sample profile 被本仓生产源码行数检查误计；源码限制未放宽。

## 实际检查

| 检查 | 实际结果 |
| --- | --- |
| `go test ./...` | exit 0；1342 顶层／3110 含子测试 pass，186 顶层／243 含子测试 skip，0 fail；25 测试 package pass、6 无测试 package |
| `go test -race ./...` | exit 0；同样 1342／3110 pass、186／243 skip、0 fail，无 Go race 报告 |
| 真实 PowerShell PTY | 最终定向两轮均七阶段完成、测试 shell 正常 exit 0；最终全仓普通／race 内又各实际执行一轮，分别 5.12s／6.16s。不相加为独立覆盖 |
| 配置脚本执行测试 | 4 项 PowerShell mock 用例 exit 0，实际执行，0 skip；覆盖支持、缺失参数和失败时保留 shell |
| `go vet ./...`／`go mod verify` | 均 exit 0；all modules verified |
| Windows amd64 产品／Manager 测试交叉构建 | 两者 exit 0；仅编译，不是 Windows 执行 |
| source limits／catalog `check --generated`／diff check | 均 exit 0；339 条设计基线仍未回填执行 |

最终普通／race 的未变化 package 可复用 Go 缓存；新 shellintegration package 及真实 PTY 均实际执行。native fixture 使用真实 PowerShell 7.5.4、真实 PTY 和合成文件，分别观察：固定模块／配置、历史行内显示、右箭头接受后未执行、Enter 只执行一次、Tab 菜单先接受后提交、Esc／Ctrl+C 后 shell 可继续、前缀历史、Ctrl+R 搜索、中文路径补全。它不是 mock shell，也没有使用个人历史。

[证据索引](2026-12-15-shell-history-completion-evidence/index.json)保存首次失败、修复后输出、最终逐项 JSON、源码／模块指纹及原始／压缩校验和。2392 项指纹含历史测试／实验源码及根 module 文件，并非全部产品文件。Windows 产品 exe SHA256 `c33f8497ad4b265dc530fca79ddf4321226882f401daeca0904fd57fc33315f2`；Manager 测试 exe `21dec792d726e1db11f6370c18318f010947a5a46ee1f2a67c700a06d2b80206`，均是本地工作树验证构建，不是干净发布物。测试用官方 PowerShell macOS tar.gz SHA256 `cd16a04c1b99cdacbdc0337b0fd0da50dbf1a8b4e8437bcb4ca9118ef729211a`，不随产品分发。

## 委派

两份 CodexSaver bounded work packet（配置脚本／测试、纯参数转换／测试）均在工具请求阶段失败，分别 32.802s／1.584s、0 API calls，无 worker 补丁。Codex 接手全部实现、bridge 来源复核、检查与整合，没有将建议或未运行命令算通过。

## 范围限制

现有 Windows 测试机的 SSH 连接超时，未写入该机文件、会话或全局设置。真实 PTY 是 macOS PowerShell，本机原生成功不等于 Windows PowerShell 5.1／Windows Terminal／psmux 整包接受。Windows 管理接入的模型测试单独编译、未在本机执行；真实 Windows、新 module 资源开销、IME／完整终端矩阵和日常 demo 操作仍待验。旧 Run 不注入，公开 Alpha 7 和用户 demo 未更新；没有发布新版本。设计 catalog 保持 designed/not_run，具体部分执行不回填整套接受。
