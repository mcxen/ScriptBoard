package sba

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"slices"
	"strings"
)

func attr(s string) string { var b bytes.Buffer; _ = xml.EscapeText(&b, []byte(s)); return b.String() }

// BarSource lowers model-first definitions into the EXISTING native renderer.
// A render calls model(env) exactly once. Views only project fields from that
// snapshot. There is no other runtime, and no per-window acquisition loop.
func (d Definition) BarSource(id, name, version, source string) (string, error) {
	if err := d.Validate(); err != nil {
		return "", err
	}
	if d.Provider.Adapter != "model-js" {
		return "", errors.New("not a model-js definition")
	}
	if strings.TrimSpace(source) == "" {
		return "", errors.New("empty model source")
	}
	views, err := json.Marshal(d.Views)
	if err != nil {
		return "", err
	}
	windows, err := json.Marshal(d.Windows)
	if err != nil {
		return "", err
	}
	var native []string
	for _, i := range []struct{ window, role string }{{"home", "card"}, {"panel", "panel"}, {"detail", "detail"}, {"desktop", "desktop"}, {"dock", "dock"}} {
		if _, ok := d.Windows[i.window]; ok && !slices.Contains(native, i.role) {
			native = append(native, i.role)
		}
	}
	var b strings.Builder
	b.WriteString("<bar id=\"" + attr(id) + "\" title=\"" + attr(name) + "\" version=\"" + attr(version) + "\"")
	if len(native) > 0 {
		b.WriteString(" surfaces=\"" + strings.Join(native, ",") + "\"")
	}
	b.WriteString(">")
	if len(d.Params) > 0 {
		b.WriteString("<inputs>")
		for _, p := range d.Params {
			inputType := p.Type
			if inputType == "text" {
				inputType = "string"
			}
			b.WriteString("<input name=\"" + attr(p.ID) + "\" type=\"" + attr(inputType) + "\" label=\"" + attr(p.Label) + "\" default=\"" + attr(p.Default) + "\"/>")
		}
		b.WriteString("</inputs>")
	}
	b.WriteString("<script><![CDATA[\n")
	code := source + "\nconst __sbaViews = " + string(views) + ";\nconst __sbaWindows = " + string(windows) + ";\n" + viewRuntime
	b.WriteString(strings.ReplaceAll(code, "]]>", "]]]]><![CDATA[>"))
	b.WriteString("\n]]></script></bar>")
	return b.String(), nil
}

const viewRuntime = `
export default {
 render(env) {
   const data = model(env);
   if (!data || typeof data !== "object" || Array.isArray(data) || typeof data.then === "function") throw Error("SBA model(env) must return a record synchronously");
   const text = (value, size) => ({type:"Text", props:{fontSize:size}, children:[value]});
   const projection = id => {
     const v = __sbaViews[__sbaWindows[id].view];
     const values = v.fields.map(f => {
       const n = Object.prototype.hasOwnProperty.call(data, f.key) ? data[f.key] : null;
       return (f.label ? f.label + ": " : "") + (n === undefined || n === null ? "" : String(n)) + (f.suffix || "");
     });
     const label = values.join(" · ");
     if (id === "menuBar") return {title:label, tooltip:v.title || label};
     if (v.type === "text") return {type:"Column",props:{padding:12},children:[text(label,14)]};
     const children = [];
     if(v.title) children.push(text(v.title,14));
     values.forEach((s,i)=>children.push(text(s,v.type==="metric" && i===0 ? 24 : 14)));
     return {type:"Column",props:{padding:16,gap:8},children:children};
   };
   const out = {};
   const role = {home:"card",menuBar:"tray",panel:"panel",desktop:"desktop",dock:"dock",detail:"detail"};
   Object.keys(__sbaWindows).forEach(id => {out[role[id]] = projection(id)});
   return out;
 }
};
`
