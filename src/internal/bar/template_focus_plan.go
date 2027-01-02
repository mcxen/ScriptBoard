package bar

func init() {
	builtinTemplates = append(builtinTemplates, Template{
		ID: "focus-plan", Name: "Focus Plan", Style: "Interactive Glass", Category: "life", Icon: "clock",
		Description:      "Choose a focus preset, edit a session plan and optionally send a system notification.",
		RecommendedWidth: 336, Tags: []string{"form", "table", "notifications"},
		Features:    []string{"Input", "NumberInput", "Select", "Slider", "Checkbox", "Table", "$metrix.notify"},
		DesignNotes: "Use unique keys for MCP interactions. Select a preset by row, sort by column and change the duration or break before saving.",
		Source:      focusPlanSource,
	})
}

const focusPlanSource = `<bar id="focus-plan" title="Focus Plan" version="1.0.0" category="life" icon="clock" material="glass">
  <permissions><storage/><notifications/></permissions>
  <script><![CDATA[
    let task = "", minutes = 25, rest = 5, mode = "work", enabled = false;
    let sortKey = "minutes", descending = false, selected = "classic", status = "";
    const saved = $metrix.storage.get("plan");
    if (saved) {
      const plan = JSON.parse(saved);
      task = plan.task; minutes = plan.minutes; rest = plan.rest; mode = plan.mode; selected = "";
    }
    export default {
      render(env) {
        const t = (zh, en) => env.lang === "zh" ? zh : en;
        const title = t("专注计划", "Focus plan");
        const presets = [
          {id:"short", name:t("短时", "Short"), minutes:15, rest:3},
          {id:"classic", name:t("经典", "Classic"), minutes:25, rest:5},
          {id:"deep", name:t("深度", "Deep work"), minutes:50, rest:10}
        ];
        presets.sort((left, right) => (left[sortKey] === right[sortKey] ? 0 : left[sortKey] < right[sortKey] ? -1 : 1) * (descending ? -1 : 1));
        const save = async () => {
          $metrix.storage.set("plan", JSON.stringify({task, minutes, rest, mode}));
          status = t("已保存", "Saved");
          if (enabled) {
            try {
              await $metrix.notify({id:"plan", title, body:(task || title) + " · " + minutes + " + " + rest + " min", silent:true});
              status = t("已提交通知", "Notification submitted");
            } catch (err) {
              status = t("已保存，通知未发送", "Saved, notification failed");
              $metrix.log(String(err));
            }
          }
        };
        return {
          tray: {title:minutes + "m", icon:"lucide:clock", tooltip:task || title},
          panel: h("Column", {preferredWidth:336, gap:10, padding:[10,16,16,16], fillWidth:true, safeArea:true},
            $ui.topBar({icon:"clock", title}),
            $ui.input({key:"task", placeholder:t("本次任务", "Session name"), maxLength:60,
              value:task, onChange:value => { task = value; status = ""; }, onSubmit:value => { task = value; return save(); }}),
            h("Row", {gap:10, fillWidth:true, alignItems:"center"},
              $ui.select({key:"mode", label:t("类型", "Category"), value:mode, fillWidth:false, grow:1, basis:0,
                options:[{label:t("工作","Work"), value:"work"}, {label:t("学习","Study"), value:"study"}],
                onChange:value => { mode = value; status = ""; }}),
              $ui.numberInput({key:"minutes", label:t("专注（分钟）","Focus (min)"), value:minutes, min:1, max:120, step:1,
                grow:1, basis:0, onChange:value => { minutes = value; selected = ""; status = ""; }})),
            $ui.slider({key:"rest", label:t("休息 ","Break ") + rest + " min", value:rest, min:1, max:15, step:1,
              onChange:value => { rest = value; selected = ""; status = ""; }}),
            $ui.divider(),
            $ui.table({key:"presets", selected, sortKey, sortDesc:descending, rows:presets,
              columns:[{key:"name", label:t("预设","Preset"), weight:1.5}, {key:"minutes", label:t("专注","Focus"), align:"right"}, {key:"rest", label:t("休息","Break"), align:"right"}],
              onSort:key => { descending = sortKey === key && !descending; sortKey = key; },
              onSelect:id => {
                const preset = presets.find(row => row.id === id);
                selected = id; minutes = preset.minutes; rest = preset.rest; status = "";
              }}),
            $ui.checkbox({key:"notify", label:t("保存时发送系统通知","Notify me on save"), checked:enabled, onChange:value => { enabled = value; status = ""; }}),
            h("Row", {fillWidth:true, alignItems:"center", gap:8}, h("Text", {fontSize:11, textColor:"textMuted", grow:1, minWidth:0, singleLine:true}, status),
              h("Button", {key:"save", variant:"soft", shrink:0, onClick:save}, t("保存计划","Save plan"))))
        };
      }
    };
  ]]></script>
</bar>`
