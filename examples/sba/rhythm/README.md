# 节律 · SBA v1

本例包装 ScriptBoard 已有的 `bar.BuiltinRhythmBar` v1.1.3 原始 XML/JavaScript，字节不变。其原生 Panel 和 Split Detail 共用一份水量、站立记录与参数，不重新实现界面。卡片与普通悬浮等旧宿主可从已有 Panel 回退；没有额外的原生投影。

IR 选择原生 BAR 适配器和 `sqlite-kv.v1` 本地存储；从此包安装的组件记录由支持 SQLite 的宿主维护，包内没有 DB、个人记录或宿主配置。预览由真实 MyGo 副本使用合成离线记录渲染。

宿主版本须支持 SBA v1 和 SQLite 功能。本例没有远端调用。正式源文件历史仍在 ScriptBoard 的既有 Git 仓库，本包只是已有 v1.1.3 源码的分发示例，不是伪造新版本。

预览由测试使用 MyGo 原生渲染输出：Panel 364×438、Detail 实际首屏可见内容 1180×760（外层 1180×900 舞台空边裁去），并排组合，无缩放；详情下方可继续滚动。命令：

    SB_RHYTHM_PREVIEW_DIR=/tmp/rhythm-preview go test -count=1 -run '^TestSBARhythmSQLiteSyntheticHistoryAndNativePreviews$' ./src
