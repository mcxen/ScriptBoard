package monitor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"scriptboard/src/internal/store"
)

func WidgetID(device, id string) string {
	return "monitor-" + device + "-" + id
}

func UpgradeWidget(script *store.Script) bool {
	if !script.IsBar() || !strings.HasPrefix(script.ID, "monitor-") {
		return false
	}
	updated := strings.Replace(widgetSource, "MONITOR_ID", script.ID, 1)
	if script.Source != strings.Replace(updated, widgetIcon, "", 1) {
		return false
	}
	script.Source = updated
	return true
}

func Pin(storage *store.Store, device string, state State, menu bool) (store.Script, error) {
	if len(device) != 20 || !validID.MatchString(device) || !validID.MatchString(state.ID) {
		return store.Script{}, errors.New("invalid monitor binding")
	}
	id := WidgetID(device, state.ID)
	source := strings.Replace(widgetSource, "MONITOR_ID", id, 1)
	script, exists := storage.Script(id)
	settings := storage.Settings()
	placement := settings.Placement(id, true)
	if exists {
		UpgradeWidget(&script)
		if !script.IsBar() || script.Source != source {
			return store.Script{}, errors.New("widget already exists with a different source")
		}
	} else {
		script = store.Script{ID: id, Name: state.Title, Kind: store.KindBar, Source: source, Origin: store.OriginUser}
		placement.MenuBar = false
	}
	script.Home = true
	placement.Enabled = true
	placement.MenuBar = placement.MenuBar || menu
	settings.SetPlacement(id, true, placement)
	settings.UpdateComponent(script, func(c *store.ComponentConfig) { c.Home.Visible = true })
	return script, storage.SaveComponent(script, &settings)
}

func (folder Folder) WidgetClient(script store.Script) *http.Client {
	binding, ok := strings.CutPrefix(script.ID, "monitor-")
	if !ok || len(binding) < 22 || binding[20] != '-' || !validID.MatchString(binding[:20]) ||
		!validID.MatchString(binding[21:]) || script.Source != strings.Replace(widgetSource, "MONITOR_ID", script.ID, 1) {
		return nil
	}
	return &http.Client{Timeout: 8 * time.Second, Transport: widgetTransport{folder, binding[:20], binding[21:]}}
}

type widgetTransport struct {
	folder     Folder
	device, id string
}

func (binding widgetTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.String() != "https://monitor.invalid/state" {
		return nil, errors.New("invalid monitor endpoint")
	}
	var result any
	var err error
	switch request.Method {
	case "GET":
		result, err = binding.folder.RemoteRead(request.Context(), binding.device, binding.id)
	case "POST":
		if request.Body == nil {
			return nil, errors.New("request body required")
		}
		defer request.Body.Close()
		var command Command
		if err = decode(request.Body, &command, maxCommand); err == nil {
			result, err = binding.folder.RemoteSubmit(request.Context(), binding.device, binding.id, command)
		}
	default:
		return nil, errors.New("unsupported monitor request")
	}
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(bytes.NewReader(raw)), ContentLength: int64(len(raw)), Request: request}, nil
}

const widgetIcon = `      h("Icon",{name:"kubai:" + (!online ? "wifi-off" :
        data.status==="failed" ? "circle-alert" : data.status==="completed" ? "circle-check" :
        data.type==="camera" ? "camera" : data.type==="window" ? "screen-share" :
        data.type==="download" ? "download" : data.type==="service" ? "server" :
        data.type==="task" ? "loader-circle" : "activity"), size:16,
        textColor:!online || data.status==="failed" ? "warning" : "textMuted",
        animation:online && data.status==="running" ? "loop" : "hover"}),
`

const widgetSource = `<bar id="MONITOR_ID" title="Monitor" icon="activity" category="system" refresh="1m">
<permissions><network origin="https://monitor.invalid"/></permissions>
<script><![CDATA[
const endpoint = "https://monitor.invalid/state";
let current = null, online = false, busy = false, problem = false, draft = {}, scope = "";
async function load() {
  try {
    const response = await fetch(endpoint);
    if (!response.ok) throw Error("offline");
    const next = await response.json();
    const key = JSON.stringify([next.requestId, next.params]);
    if (key !== scope) { scope = key; draft = {}; problem = false; }
    current = next;
    online = true;
  } catch (_) { online = false; if (current) current.image = ""; }
}
async function submit(action, revision) {
  if (busy || !online || !current || current.pending || current.revision !== revision) return;
  busy = true; problem = false;
  try {
    const params = {};
    for (const field of current.params || []) {
      if (draft[field.key] === undefined) continue;
      let value = draft[field.key];
      if (typeof field.value === "number") {
        if (!String(value).trim() || !Number.isFinite(Number(value))) throw Error("number");
        value = Number(value);
      }
      params[field.key] = value;
    }
    const response = await fetch(endpoint, {method:"POST", body:JSON.stringify({revision, action, params})});
    if (!response.ok) throw Error("failed");
    current.pending = true;
    draft = {};
  } catch (_) { problem = true; }
  busy = false;
  await load();
}
export default {
  scheduled:load,
  render(env) {
    const t = (zh,en,ja,ru) => ({zh,en,ja,ru})[env.lang] || en;
    const data = current || {};
    const title = data.title || "Monitor";
    const labels = {
      idle:t("空闲","Idle","待機中","Ожидание"),
      running:t("执行中","Running","実行中","Выполняется"),
      waiting:t("待确认","Review","確認待ち","Проверка"),
      completed:t("已完成","Done","完了","Готово"),
      failed:t("失败","Failed","失敗","Ошибка"),
      live:t("共享中","Sharing","共有中","Трансляция")
    };
    const status = !online ? t("离线","Offline","オフライン","Нет связи") :
      data.pending ? t("待处理","Pending","処理待ち","В ожидании") :
      Object.prototype.hasOwnProperty.call(labels,data.status) ? labels[data.status] : data.status || t("在线","Online","オンライン","В сети");
    const percent = data.progress ? Math.floor(data.progress.value / data.progress.max * 100) : null;
    const line = (text, props) => h("Text", Object.assign({fontSize:12, fontFeatures:"tnum", singleLine:true}, props), text);
    const heading = h("Row",{fillWidth:true, gap:8, align:"center"},
` + widgetIcon + `      line(title,{grow:1,minWidth:0,fontWeight:600,fontSize:14}), line(status,{textColor:online?"textMuted":"warning"}));
    const summary = [heading,
      percent !== null && line(percent+"%",{fontSize:28,fontWeight:450}),
      percent !== null && h("Progress",{percent, height:6, ariaLabel:title}),
      data.message && line(data.message,{textColor:"textMuted", singleLine:false}),
      !online && data.updatedAt && line(data.updatedAt,{textColor:"textMuted"})];
    const image = height => data.image && h("Image",{src:data.image, key:"frame", height, fillWidth:true, fit:"contain", fadeMs:0});
    const metrics = data.metrics || [];
    const primary = percent === null && !data.image && metrics.length ? metrics[0] : null;
    const reading = primary && line(primary.value,{fontSize:26,fontWeight:450});
    const controls = online && data.writable && !data.pending && !busy;
    const revision = data.revision;
    const fields = (data.params || []).map(field => {
      const label = field.label || field.key;
      if (!controls) return line(label + " · " + field.value);
      const value = draft[field.key] === undefined ? field.value : draft[field.key];
      const props = {label, key:"field-"+field.key, onChange:next=>{draft[field.key]=next; problem=false;}};
      return typeof field.value === "boolean" ? $ui.checkbox(Object.assign(props, {checked:value}))
        : $ui.input(Object.assign(props, {value:String(value)}));
    });
    const actions = controls ? (data.actions || []).map(item =>
      h("Button",{variant:"soft",key:"action-"+item.id,onClick:()=>submit(item.id,revision)},item.label || item.id)) : [];
    if (controls && Object.keys(draft).length) actions.push(h("Button",{key:"apply",variant:"soft",onClick:()=>submit("",revision)},t("应用参数","Apply","適用","Применить")));
    return {
      tray:{title:!online ? status : percent !== null ? percent+"%" : primary ? primary.value : status,progress:online?percent:null,tooltip:title+" · "+status},
      card:h("Column",{padding:14,gap:8,fillWidth:true},...summary,reading,
        primary && line(primary.label,{textColor:"textMuted"}),image(percent===null?110:72)),
      panel:h("Column",{preferredWidth:332,minHeight:80,maxHeight:560,padding:14,gap:9,fillWidth:true},
        ...summary,image(180),
        ...metrics.map(metric=>line(metric.label+"   "+metric.value)),
        ...fields,...actions,
        problem && line(t("提交失败，请检查参数或刷新","Check values or refresh","入力を確認してください","Проверьте параметры"),{textColor:"danger"}),
        ...(data.logs || []).slice(-12).map(text=>line(text,{textColor:"textMuted",singleLine:false})))
    };
  }
};
]]></script></bar>`
