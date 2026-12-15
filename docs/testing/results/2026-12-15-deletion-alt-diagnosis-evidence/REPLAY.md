# 隔离重放

源基线：main `71be3f82`，Go 1.27.4。诊断代码是本目录的 `diagnostic_test.go.txt`，依赖当时仓库已有 UI 测试 helpers，不编入产品或正常测试目录。只用临时 SQLite 与受控后台；无网络／用户数据／真实 Windows 进程。

在仓库根运行，用临时 JSON 映射 overlay，保持工作树产品文件不变：

```sh
python3 - <<'PY'
import json,pathlib,tempfile
root=pathlib.Path.cwd()
source=root/'docs/testing/results/2026-12-15-deletion-alt-diagnosis-evidence/diagnostic_test.go.txt'
p=pathlib.Path(tempfile.gettempdir())/'asd-deletion-alt-diagnostic-overlay.json'
p.write_text(json.dumps({'Replace':{str(root/'internal/ui/deletion_alt_diagnostic_test.go'):str(source)}}))
print(p)
PY
```

将打印的临时 JSON 作为下列 `OVERLAY_PATH`（按实际路径替换）：

```sh
go test -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosis(External|Local)' -v -count=1
go test -race -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosis(External|Local)' -v -count=10
go test -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosisDesiredRevocation' -v -count=1
```

前两项预期 exit 0，表示复现／对照成立；最后一项在未修复源上**预期 exit 1**，其失败是不变量的 RED，不能当作已修复通过。不要把整个 overlay 的所有测试一次 pass 作为当前预期。

原定向回归：

```sh
go test ./internal/ui ./internal/manager ./internal/store ./internal/backend -run 'Test.*(Delet|Deleted|AltNavigationSkipsRetainedNoninteractiveViews|ChangedRunCannotCaptureAttachOrStop)' -count=1
```

本轮未执行完整 Windows／psmux／实体桌面，不作上述环境接受。
