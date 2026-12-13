# 2026-12-13：历史滚动后输入光标停在旧行

关联 [ADR-0108](../../adr/0108-scrollback-input-cursor.md)、FL-018、TC-TRM-020。用户明确是终端输入文字的光标，上下滚动后停在旧位。沿 diagnose 先建立回放，再区分后台状态、UI投影与宿主渲染，不把鼠标指针或输入坏包混为同一问题。

## 复现、原因与修改

实际 Tea 程序的9步上下滚动回放，包括固定和变化光标位置，均输出最后的正确定位序列，未复现通用renderer停留。实际 Windows 私有普通PowerShell则重现：live草稿光标(24,30)，上翻offset3／6／9时live已Hidden，原生copy cursor仍为(24,30)，UI无条件选择后者。随后下翻到0，后端退出copy并恢复同一草稿光标。这不是缺少新画面；sequence和历史偏移都已更新。

复现后按顺序核对三项假设：普通历史浏览误显示copy cursor、后端copy坐标没有随页变化、宿主没有重新定位。模型RED和Windows真实shell RED锁定第一项：历史页出现与原输入位置相同的复制光标；后端保留复制光标是原生复制行为，不在UI猜测或改写其坐标。未确认的其他renderer或宿主问题不顺带修。

仅在原FIFO实际准入时记当前连接的滚轮浏览意图。CopyMode且offset>0、没有选区的普通浏览不显示该copy cursor；回到live直接用本帧输入光标。显式复制／指针和终端按键、文字、粘贴清除浏览意图；选区和搜索仍使用原生光标。resize／refresh保留意图，拒绝准入不修改它，断开清除。原模式／offset／选区／输入发送和权限仍由既有连接负责；没有额外shell命令、光标假坐标、第二历史、持久化字段、依赖或runtime变化。全部样式保持原tokens。

## TDD 与本机检查

模型RED：offset3仍显示旧光标 `X:39 Y:31`（含产品原点）。六项顶层模型回归覆盖3／6／9／6／3历史页及live恢复、四种明确复制操作／选区、连接隔离、拒绝队列、resize／refresh与搜索提示；最终race各重复10次通过。既有原生copy cursor和搜索测试保持。

本机完整Go／race各3051通过（1304顶层），243 skip（186顶层）；vet、mod verify、两种backend tags、固定Tea／UV指纹、source limits和catalog全部exit0，命令与计数见检查清单。源码分支只有UI显示策略，Windows fixture修正不计作产品修复；普通Go检查不能代替Windows实际执行。TC-TRM-020扩充设计再生成，339例仍designed/not_run；catalog不执行产品测试。

## Windows 实际范围

使用同一Windows 10 19045主机、私有runtime和全新TEMP／XDG／metadata／namespace。PowerShell `-NoProfile -NoExit` 在首个输入循环前将PSReadLine历史路径改到本次合成文件且SaveNothing，未读用户历史；生成80条编号输出，键入未提交 `draft_2718`，按实际UI输入路径滚轮上下翻页。未打开用户工作台或调用前台／剪贴板API。

未修复逻辑的真实Windows RED：历史offset3／6／9全部`projected=(true,24,30)`，失败三次；回live的原草稿仍在。后续修复记录分别检查普通历史隐藏、显式Up恢复原生copy cursor、再次滚轮隐藏、下翻回实时页恢复同一草稿和输入位置。原生输出适配器按产品入口接 `ObserveHostOutput`，保留copy输入宿主能力门禁，不为测试绕过真实拒绝。

首轮GREEN尝试的失败保留：新增拒绝队列模型把光标放在最后一行，原有错误页脚正确遮挡后，被错误地当成浏览意图改变；测试移到未被页脚遮挡的格并保留准入断言。新原生用例最初直接io.Discard，遗漏产品宿主输出适配器，复制按键被既有门禁拒绝，旧光标和回live光标被错误页脚遮挡；只补测试入口，不放宽产品权限。既有程序状态fixture偶发与Go截断写同一个phase.txt，ReadAllText共享冲突使其退出；改为八个不可变编号空标记，事件顺序／期望／实际程序状态不改。该失败全套为555/1480通过、3顶层失败、13 skip，保留原始日志；最终全套使用已修驱动／fixture重新执行。最初构建字段名／nil channel错误和未带失败断言的诊断输出另留，不当产品RED或GREEN。

最终完整Windows UI为558顶层／1483含子测试通过，0失败，13 skip；定向两项原生复验2/2通过、0 skip。五个已结束测试任务清除，私有测试映像0，未强制结束OS进程、未调用剪贴板API。计数按轮次分别记账，不合计重复执行；二进制／源码hash见[证据目录](2026-12-13-scroll-cursor-evidence/)。全套原有opt-in skip单独记录，不能把模型／有界ConPTY／合成轮询说成实体滚轮、所有Windows Terminal／IME／真实Agent或发布接受。

## 调查与交付状态

本轮两项只读调查交由DeepSeek v4-pro：renderer草稿提示insertAbove可能性，但本轮普通scroll定位回放未复现，未改renderer；UI草稿建议额外offset门禁及改变轮滚焦点，未覆盖真实CopyCursor复现，未应用其patch，不改变既有指针区域与键盘焦点分离。第二项自动验证因环境没有PATH中的go返回127；草稿不算通过，Codex审查后接手实际TDD、Windows和完整Go检查。

Context7精确2.1.2索引不可用，只返回beta.6的View.Cursor／NewCursor通用说明和v1 HideCursor片段；以固定Tea2.1.2实际源码及回放为准，不引入旧HideCursor API或升级依赖。现有上游许可与来源头保留，本轮显示策略／回归为ASD独立实现。

实现提交 `a80dbcb8a538ecc90c7ead3f3f09130770fdb04d`；clean ordinary Windows构建 `asd-scroll-cursor-a80dbcb8.exe`，28,019,200字节，SHA256 `51a782418d9ed0550971ad71c6257ff27dce34a16ac16208cd8577fe9697b3f3`，`vcs.modified=false`。两个交付输入在Windows验hash，新旧compatibility逐项相同。

本轮观察到原demo UI已退出，无需再次请求关闭。2026-12-13T13:07:48Z持现有updater锁、无pending／intent且原alpha摘要未变后原子切换；原 `Agent Session Desk v2 Status Test` 快捷方式解析到clean a80dbcb8。原程序和alpha备份保留，4/4后台runtime的PID／FILETIME前后完全一致，用户data读写0、启动工作台0；runtime／namespace／快捷方式与原UV许可证保持。新清单SHA256 `b8ec959910a522948a51e8737e0382cc23f6a1f4bfe84d20872ee1290fd0bcdc`，实际凭据为证据目录 `demo-delivery.json`。
