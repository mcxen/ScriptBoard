package bar

func init() {
	builtinTemplates = append(builtinTemplates, Template{
		ID: "task-board", Name: "Task Board", Style: "Live progress", Category: "developer", Icon: "activity",
		Description:      "Track a local job, edit its parameters at a checkpoint and continue.",
		RecommendedWidth: 336, Tags: []string{"task", "progress", "python", "json"},
		Features:    []string{"tray.progress", "Progress", "Input", "Checkbox", "$metrix.task", "dynamicHeight"},
		DesignNotes: "Use bar_get to find taskPath and replyPath. Try mockTask in bar_preview before connecting a local producer.",
		Source:      taskBoardSource,
	})
}

const taskBoardSource = `<bar id="task-board" title="Task Board" version="1.0.0" category="developer" icon="activity" material="popover">
  <permissions><task/><clipboard/></permissions>
  <script><![CDATA[
    let scope = "", draft = {}, note = "";
    export default {
      render(env) {
        const t = (zh, en) => env.lang === "zh" ? zh : en;
        const task = $metrix.task.read();
        const status = task ? task.status : "idle";
        const waiting = status === "waiting";
        const ready = task && status !== "invalid";
        const params = waiting ? task.params || {} : {};
        const page = JSON.stringify([task && task.runId, waiting && task.requestId]);
        if (scope !== page) {
          scope = page;
          draft = Object.assign({}, params);
          note = "";
        }
        const title = task && task.title || t("任务看板", "Task Board");
        const states = {
          idle: t("等待任务", "Idle"), running: t("执行中", "Running"),
          waiting: t("待确认", "Review"), completed: t("已完成", "Done"),
          failed: t("失败", "Failed"), cancelled: t("已取消", "Cancelled"),
          invalid: t("格式错误", "Invalid JSON")
        };
        const label = waiting && task.submitted ? t("已提交", "Sent") : states[status];
        const color = status === "completed" ? "success" : waiting ? "warning" :
          status === "failed" || status === "invalid" ? "danger" : "accent";
        const heading = h("Row", {fillWidth:true, alignItems:"center", gap:8},
          h("Icon", {name:"activity", size:15, color:"textMuted"}),
          h("Text", {fontSize:13, fontWeight:600, grow:1, minWidth:0, singleLine:true}, title),
          h("Text", {fontSize:12, textColor:color, singleLine:true}, label));
        const copy = () => {
          note = $metrix.task.copyPath() ? t("路径已复制", "Path copied") : t("请先保存组件", "Save the component first");
        };
        const submit = () => {
          const next = Object.assign({}, draft);
          for (const key of Object.keys(params)) {
            if (typeof params[key] === "number") {
              if (!String(next[key]).trim() || !Number.isFinite(Number(next[key]))) {
                note = t("请输入有效数字：", "Enter a valid number for ") + key;
                return;
              }
              next[key] = Number(next[key]);
            }
          }
          try {
            $metrix.task.respond({runId:task.runId, requestId:task.requestId, params:next});
            note = "";
          } catch (err) {
            note = String(err);
          }
        };
        const controls = waiting && !task.submitted ? Object.keys(params).map(key => {
          const props = {key:"param:" + key, label:(task.paramLabels && task.paramLabels[key]) || key,
            onChange:value => {draft[key] = value; note = "";}};
          return typeof params[key] === "boolean"
            ? $ui.checkbox(Object.assign(props, {checked:draft[key]}))
            : $ui.input(Object.assign(props, {value:String(draft[key])}));
        }) : [];
        const percent = ready ? (task.estimated ? "≈" : "") + task.progress + "%" : "";
        const rows = ready ? (task.steps || []).slice(0, 32).map((name, index) => {
          const done = index < task.completed;
          const current = index === task.completed && status !== "completed";
          return h("Row", {fillWidth:true, gap:9, alignItems:"center"},
            h("Text", {width:18, fontSize:12, fontFeatures:"tnum", textColor:done ? "success" : current ? color : "textFaint"},
              done ? "✓" : String(index + 1)),
            h("Text", {fontSize:12, grow:1, minWidth:0, singleLine:true, fontWeight:current ? 600 : 400,
              textColor:current ? "text" : "textMuted"}, name));
        }) : [];
        return {
          tray: {
            title:status === "running" || status === "completed" ? percent : label,
            progress:ready ? task.progress : null,
            icon:ready ? "" : "lucide:activity",
            tooltip:[title, label, percent, task && task.message].filter(Boolean).join(" · ")
          },
          panel:h("Column", {preferredWidth:336, minHeight:116, maxHeight:520, dynamicHeight:true,
            padding:[10,16,16,16], gap:10, fillWidth:true, safeArea:true, pageKey:page},
            heading,
            ready && h("Row", {fillWidth:true, alignItems:"center"},
              h("Text", {fontSize:26, fontWeight:500, fontFeatures:"tnum"}, percent), $ui.spacer(),
              h("Text", {fontSize:12, fontFeatures:"tnum", textColor:"textMuted"},
                task.completed + " / " + task.total + t(" 步已完成", " steps done"))),
            ready && h("Progress", {value:task.progress, height:5, color, trackColor:"surfacePressed"}),
            task && !!task.message && h("Text", {fontSize:12, textColor:"textMuted", wrap:true}, task.message),
            !task && h("Text", {fontSize:12, textColor:"textMuted", wrap:true},
              t("将脚本进度写入 task.json，面板会自动更新。", "Write progress to task.json to update this panel.")),
            rows.length > 0 && $ui.divider(),
            rows.length > 0 && h("Scroll", {maxHeight:240, fillWidth:true}, h("Column", {gap:6, fillWidth:true}, rows)),
            waiting && $ui.divider(), controls,
            waiting && task.submitted && h("Text", {fontSize:12, textColor:"textMuted"},
              t("等待脚本读取回执…", "Waiting for the script to read the reply…")),
            !!note && h("Text", {fontSize:12, textColor:"textMuted", wrap:true}, note),
            h("Row", {fillWidth:true, alignItems:"center"},
              h("Button", {key:"path", variant:"ghost", onClick:copy}, t("复制任务文件路径", "Copy task file path")),
              $ui.spacer(),
              waiting && !task.submitted && h("Button", {key:"continue", variant:"soft", onClick:submit}, t("继续执行", "Continue"))))
        };
      }
    };
  ]]></script>
</bar>`
