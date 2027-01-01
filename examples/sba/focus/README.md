# 专注计数

每完成一次专注，在 Panel 点击「记录一次」。Detail 可以撤销，次数最低为零。计数累计保存在本机，超过八次后仍可记录。

- Card 在可用宽度至少 260 且高度至少 136 时显示进度条，空间较小时显示数字摘要。
- 桌面悬浮窗复用 Card，按自己的可用空间选择分支。
- Panel 和 Detail 共用同一个运行实例。切换视图不会额外写入计数。

在 ScriptBoard 仓库根目录执行 `go run ./src/cmd/sba pack -in examples/sba/focus -out focus.sba`。用支持统一模块的客户端导入生成的文件。
