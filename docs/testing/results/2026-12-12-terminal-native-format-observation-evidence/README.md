# ADR-0097 §6.19：原生格式观察证据

从`6781806d`接续。[实际报告](../2026-12-12-terminal-native-format-observation.md)区分真实Main／PTY、定向等待、函数片段、Unix runtime、Windows交叉构建及未执行实机。index记录原始／gzip大小与SHA256，gzip mtime=0；不含可执行文件、用户终端正文／form／凭据。原工作目录`/private/tmp/asd-v2-native-getters-20261212`不保证永久存在。

**最终源只有complete／complete-fixed／complete-tests，定向故障源complete-fault另列。**早期目录名final／sealed并不表示最终签收；不要混用路径或在共用Cargo target覆盖后再从旧JSON artifact路径取binary。本轮运行测试前分别冻结binary。

| 前缀 | 实际含义 |
| --- | --- |
| 01–07 | 03／04夹具目标／非Windows空PID失败，05起只在测试源启用原child.process_id；07真实709ms Main阻塞RED |
| 08–15 | 第一版worker交接及原子hint fixture适配失败；15 incomplete恢复树不是通过证据 |
| 16 | caller仍等3500ms native返回的期限RED |
| 17–26 | 中间源、typed Win32 check、11项初始policy测试、期限及删除／多变量GREEN |
| 27–36 | Unicode复核前中间源／runtime构建及定向probe；不是最终runtime |
| 37–40 | 完整模块260 UTF16→780 UTF8名称被512B限制误拒的RED |
| 41–50 | 早期sealed角色与构建；不是最终签收 |
| 51／52 | 真实name函数片段的contextual lowercase RED／GREEN；active/check/refuse为测试stub，仅字符串语义。90记录与冻结源片段SHA的一致性 |
| 53–60 | 最终源准备、candidate注册、测试恢复及Main／native／Windows／fault构建 |
| 61–65 | 最终定向20通过、四项getter probe各3轮、完整Rust4895/95/1、Windows Main与portable-pty lib两个no-run目标 |
| 66–70 | 无fault优化runtime的96原生、9新旧互通、78profile；quiet资源及普通Go／race／vet等门禁 |
| 71–78 | 最终297／1707成员、源差异、精确95失败对照、最终产物摘要 |
| 79／80 | 最终getter结构用时、旧bundle精确pin拒绝；只读，不apply |
| 81–85 | 资源记录与原门槛派生、Go JSON Output碎片初版统计错误的说明、188 owned模块与四树逐项验证、九个精确私有镜像零匹配审计 |
| 90 | 全部可用中间manifest及函数片段来源验证，不以失败的partial树代替最终源 |
| 92／93 | 干净b192a1aa代码提交对应的8个Go Windows程序与14文件配对材料，297源成员逐字节验证；不是portable／Windows更新验收 |

## 复跑要点

先校验index和gzip，解压所需脚本到新的隔离工作目录；修改脚本中显式临时路径指向自己的新目录和独立baseline。不要覆盖已有prepared树或复用同一活跃构建目录。固定Alpha6 source ZIP、MIT上游测试tar及SHA见报告；不用master／新依赖替代。Go1.27.4、Rust1.95.0，依赖按锁文件；Windows xwin使用已验证SDK缓存，并顺序构建两个Windows测试目标，不能并行修改同一个xwin cache。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/complete
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/complete/psmux-alpha.1 --destination /isolated/complete-fixed
python3 -B tools/experiments/psmux-transport-v2/prepare_getter_fault.py \
  --source /isolated/complete-fixed/psmux-alpha.1 --destination /isolated/complete-fault
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/complete/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/complete-tests --adapt-for-asd
```

普通优化runtime及故障runtime必须独立构建／冻结。`ASD_NATIVE_GETTER_BACKEND`只指向本轮定向fault binary；运行`native_getter_backend_test.go`的四项test，-count=3。它使用原有AUTH、Main、PTY与格式路径，非Windows仅在测试源启用原child.process_id和定向native stub等待；不冒充Windows API。原始RED和中间GREEN不能以最终源重写。

完整Rust先no-run编译`--bin psmux`到外部target，立即冻结binary；`run_tests.py`定向运行format_native::tests、format_process::tests、asd_native_，随后用该冻结binary和空字符串filter跑完整套件。完整exit101须保存，`compare.py`按原95名称对照前轮日志，不能只看数量或篡改expected失败。Windows另有`cargo xwin test --no-run --target x86_64-pc-windows-msvc --bin psmux`及`-p portable-pty-psmux --lib`，均使用同一完整恢复源；不当作执行。

`run_native.py`保存无fault runtime的正常矩阵、新旧客户端及profile命令。历史Alpha5 runtime／Go client沿独立基线提供，不拿当前版本替身。quiet资源须待其他构建／测试终态后跑，保留原20场景、5轮、样式／尺寸、8MiB／16MiB门槛；`summarize_resources.py`按Package/Test重组Go JSON的分片Output，不丢记录或补0。

`run_repo_checks.py`包括完整Go／race／vet／mod verify／source500／目录与10准备器。`build_go.py`只在干净提交运行，普通／显式v2的8程序逐项核对revision及vcs.modified=false；`package_materials.py`验证297源成员和14文件摘要。普通profile仍不同于candidate runtime，不安装、不发布、不宣称Windows整包升级回退或8小时闲置已通过。
