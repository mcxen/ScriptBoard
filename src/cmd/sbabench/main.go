// Command sbabench measures only local component-loader and runtime stages.
// Its synthetic Waterlog fixtures have no fetchers, commands or external I/O.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/community"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/sbapreview"
)

const legacyJS = `export function meta(){return {name:"Waterlog"}}
export function render(){return {title:"Waterlog",big:"750 mL",sub:"Goal: 1000 mL"}}`

// Equivalent to the public model-js example's exact six output trees, without
// the generic model/field interpreter. Values are intentionally deterministic.
const legacyBar = `<bar id="waterlog-example" title="饮水记录" version="1.1.0" surfaces="card,panel,desktop,dock,detail">
<inputs><input name="cupMl" type="number" label="Cup size (mL)" default="250"/></inputs>
<script><![CDATA[
const text=(value,size)=>({type:"Text",props:{fontSize:size},children:[value]});
const stack=(title,values,metric=false)=>({type:"Column",props:{padding:16,gap:8},children:[text(title,14),...values.map((s,i)=>text(s,metric&&i===0?24:14))]});
export default {render(env){
	const cupMl=Number((env.inputs||{}).cupMl||250),cups=3,amount=cupMl*cups,goal=1000;
	const value=amount+" mL";
	return {tray:{title:value,tooltip:value},
		card:stack("Waterlog · Home",[value,"Goal: "+goal+" mL"],true),
		panel:stack("Panel",["Total: "+value,"Cups: "+cups]),
		desktop:stack("Desktop",[value],true),
		dock:{type:"Column",props:{padding:12},children:[text("Dock: "+value,14)]},
		detail:stack("Detail",["Cups: "+cups,"Per cup: "+cupMl+" mL","Total: "+value])};
}};
]]></script></bar>`

type Case struct {
	Name                 string `json:"name"`
	Kind                 string `json:"kind"`
	SourceBytes          int    `json:"sourceBytes"`
	RuntimeSourceBytes   int    `json:"runtimeSourceBytes"`
	WithoutPreviewsBytes int    `json:"withoutPreviewsBytes"`
	WithPreviewsBytes    int    `json:"withPreviewsBytes"`
	path                 string
	packaged             bool
}

type Stats struct {
	N        int     `json:"n"`
	MedianUS float64 `json:"medianUs"`
	P95US    float64 `json:"p95Us"`
}

type Result struct {
	Case
	Stages map[string]Stats `json:"stages"`
}

type Report struct {
	GOOS                string                           `json:"goos"`
	GOARCH              string                           `json:"goarch"`
	GoVersion           string                           `json:"goVersion"`
	NumCPU              int                              `json:"numCPU"`
	GOMAXPROCS          int                              `json:"gomaxprocs"`
	Samples             int                              `json:"samplesPerStage"`
	Cases               []Result                         `json:"cases"`
	PreviewOptimization map[string]sbapreview.SizeChange `json:"previewOptimization"`
}

type samples map[string][]float64

func (s samples) add(stage string, d time.Duration) {
	s[stage] = append(s[stage], float64(d.Nanoseconds())/1000)
}
func summary(raw []float64) Stats {
	v := slices.Clone(raw)
	slices.Sort(v)
	n := len(v)
	med := v[n/2]
	if n%2 == 0 {
		med = (v[n/2] + v[n/2-1]) / 2
	}
	return Stats{N: n, MedianUS: med, P95US: v[int(math.Ceil(float64(n)*0.95))-1]}
}

func equalBAR(got, want bar.Snapshot) bool {
	return reflect.DeepEqual(got.Tray, want.Tray) && reflect.DeepEqual(got.Card, want.Card) && reflect.DeepEqual(got.Panel, want.Panel) &&
		reflect.DeepEqual(got.Desktop, want.Desktop) && reflect.DeepEqual(got.Dock, want.Dock) && reflect.DeepEqual(got.Detail, want.Detail) && got.Error == ""
}

func assertBAR(got, want bar.Snapshot) error {
	if !equalBAR(got, want) {
		return fmt.Errorf("BAR output mismatch: tray=%+v home=%v/%v panel=%v/%v desktop=%v/%v dock=%v/%v detail=%v/%v error=%s",
			got.Tray, bar.CollectTexts(got.Card), bar.CollectTexts(want.Card), bar.CollectTexts(got.Panel), bar.CollectTexts(want.Panel),
			bar.CollectTexts(got.Desktop), bar.CollectTexts(want.Desktop), bar.CollectTexts(got.Dock), bar.CollectTexts(want.Dock),
			bar.CollectTexts(got.Detail), bar.CollectTexts(want.Detail), got.Error)
	}
	return nil
}

var input = engine.Input{Now: time.Unix(0, 0), Lang: "en", Theme: "light"}

func assertJS(r engine.Result) error {
	if r.Big != "750 mL" || r.Title != "Waterlog" || r.Sub != "Goal: 1000 mL" {
		return fmt.Errorf("unexpected JS output: %+v", r)
	}
	return nil
}

func (c Case) load() (string, error) {
	raw, e := os.ReadFile(c.path)
	if e != nil {
		return "", e
	}
	if !c.packaged {
		return string(raw), nil
	}
	b, e := community.OpenComponentPackage(raw)
	if e != nil {
		return "", e
	}
	return b.Detail.Source, nil
}

func presentationTimes(c Case, s samples) error {
	if !c.packaged {
		return nil
	}
	for _, stage := range []struct {
		name     string
		previews bool
	}{{"read+listing:no-images", false}, {"read+catalog:with-images", true}} {
		t := time.Now()
		raw, err := os.ReadFile(c.path)
		if err != nil {
			return err
		}
		b, err := community.ReadPackagePresentation(raw, stage.previews)
		elapsed := time.Since(t)
		if err != nil {
			return err
		}
		if stage.previews && (len(b.PreviewLight) == 0 || len(b.PreviewDark) == 0) {
			return fmt.Errorf("catalog lost preview")
		}
		if b.Detail.SBA != nil {
			if b.Detail.SBA.Listing().ID == "" {
				return fmt.Errorf("missing listing id")
			}
			if b.Detail.Source != "" || b.Detail.SBA.ProviderSource != "" {
				return fmt.Errorf("SBA presentation read provider")
			}
			if !stage.previews && (len(b.PreviewLight) > 0 || len(b.PreviewDark) > 0) {
				return fmt.Errorf("listing read preview")
			}
		}
		s.add(stage.name, elapsed)
	}
	return nil
}

func startBAR(sp bar.Spec) (*bar.Instance, error) {
	return bar.NewInstance(sp, bar.Options{Offline: true, Lang: "en", Theme: "light", Inputs: map[string]string{"cupMl": "250"}})
}

func measureCold(c Case, s samples, want bar.Snapshot) error {
	// Both engines expose explicit cache resets; keep these outside timed
	// stages so same-byte comparisons are cold at the compiler, not FS cache.
	engine.ClearCompileCache()
	bar.ClearModuleCache()
	begin := time.Now()
	src, err := c.load()
	tRead := time.Now()
	if err != nil {
		return err
	}
	if c.Kind == "js" {
		p, err := engine.CompileLang("waterlog", src, "en")
		tCompile := time.Now()
		if err != nil {
			return err
		}
		r, err := p.Run(context.Background(), input)
		end := time.Now()
		if err != nil {
			return err
		}
		if err = assertJS(r); err != nil {
			return err
		}
		s.add("read+decode", tRead.Sub(begin))
		s.add("compile+meta", tCompile.Sub(tRead))
		s.add("first-render", end.Sub(tCompile))
		s.add("cold-total", end.Sub(begin))
		return nil
	}
	sp, err := bar.Parse(src)
	tParse := time.Now()
	if err != nil {
		return err
	}
	inst, err := startBAR(sp)
	end := time.Now()
	if err != nil {
		return err
	}
	defer inst.Close()
	if err = assertBAR(inst.Snapshot(), want); err != nil {
		return err
	}
	if !inst.WaitIdle(2 * time.Second) {
		return fmt.Errorf("BAR startup did not settle")
	}
	s.add("read+decode", tRead.Sub(begin))
	s.add("parse", tParse.Sub(tRead))
	s.add("compile+VM+first-render", end.Sub(tParse))
	s.add("cold-total", end.Sub(begin))
	return nil
}

func measureWarm(c Case, s samples, want bar.Snapshot, n int) error {
	src, err := c.load()
	if err != nil {
		return err
	}
	if c.Kind == "js" {
		p, err := engine.CompileLang("waterlog", src, "en")
		if err != nil {
			return err
		}
		for i := 0; i < n; i++ {
			t := time.Now()
			compiled, e := engine.CompileLang("waterlog", src, "en")
			if e != nil {
				return e
			}
			r, e := compiled.Run(context.Background(), input)
			elapsed := time.Since(t)
			if e != nil {
				return e
			}
			if e = assertJS(r); e != nil {
				return e
			}
			s.add("warm-cached-compile+new-VM-render", elapsed)
			t = time.Now()
			r, e = p.Run(context.Background(), input)
			elapsed = time.Since(t)
			if e != nil {
				return e
			}
			if e = assertJS(r); e != nil {
				return e
			}
			s.add("warm-compiled-module:new-VM-render", elapsed)
		}
		return nil
	}
	sp, err := bar.Parse(src)
	if err != nil {
		return err
	}
	inst, err := startBAR(sp)
	if err != nil {
		return err
	}
	defer inst.Close()
	if !inst.WaitIdle(2 * time.Second) {
		return fmt.Errorf("BAR did not settle")
	}
	for i := 0; i < n; i++ {
		t := time.Now()
		clone, e := startBAR(sp)
		elapsed := time.Since(t)
		if e != nil {
			return e
		}
		e = assertBAR(clone.Snapshot(), want)
		if !clone.WaitIdle(2*time.Second) && e == nil {
			e = fmt.Errorf("clone did not settle")
		}
		clone.Close()
		if e != nil {
			return e
		}
		s.add("warm-cached-compile+new-VM-render", elapsed)
		before := inst.Snapshot().UpdatedAt
		t = time.Now()
		inst.RefreshRender()
		ok := inst.WaitIdle(2 * time.Second)
		elapsed = time.Since(t)
		if !ok || !inst.Snapshot().UpdatedAt.After(before) {
			return fmt.Errorf("warm BAR render not completed")
		}
		if e := assertBAR(inst.Snapshot(), want); e != nil {
			return e
		}
		s.add("warm-same-VM-render+barrier", elapsed)
	}
	return nil
}

func bareBundle(b community.WidgetBundle) community.WidgetBundle {
	b.PreviewLight, b.PreviewDark = nil, nil
	b.Detail.Manifest.Preview, b.Detail.Manifest.PreviewDark = "", ""
	if b.Detail.SBA != nil {
		copy := *b.Detail.SBA
		copy.Manifest.Preview, copy.Manifest.PreviewDark = "", ""
		b.Detail.SBA = &copy
	}
	return b
}

func buildCases(dir string, b community.WidgetBundle) ([]Case, error) {
	var cases []Case
	for _, f := range []struct{ kind, source string }{{"js", legacyJS}, {"bar", legacyBar}} {
		m := b.Detail.Manifest
		m.Kind, m.File = f.kind, "widget."+f.kind
		m.Name = "Waterlog"
		m.SHA256 = ""
		m.Preview, m.PreviewDark = "", ""
		native := community.WidgetBundle{Detail: community.WidgetDetail{Manifest: m, Source: f.source, Changelog: b.Detail.Changelog, Mock: b.Detail.Mock}, PreviewLight: b.PreviewLight, PreviewDark: b.PreviewDark}
		for _, variant := range []struct {
			name string
			pack func(community.WidgetBundle) ([]byte, error)
		}{
			{"raw-" + f.kind, nil}, {"legacy-zip-" + f.kind, community.PackWidgetZip}, {"sba-native-" + f.kind, community.PackSBA},
		} {
			full, bare := []byte(f.source), []byte(f.source)
			if variant.pack != nil {
				var err error
				full, err = variant.pack(native)
				if err != nil {
					return nil, err
				}
				bare, err = variant.pack(bareBundle(native))
				if err != nil {
					return nil, err
				}
			}
			path := filepath.Join(dir, variant.name)
			if err := os.WriteFile(path, full, 0600); err != nil {
				return nil, err
			}
			c := Case{Name: variant.name, Kind: f.kind, SourceBytes: len(f.source), RuntimeSourceBytes: len(f.source), WithoutPreviewsBytes: len(bare), WithPreviewsBytes: len(full), path: path, packaged: variant.pack != nil}
			loaded, err := c.load()
			if err != nil || loaded != f.source {
				return nil, fmt.Errorf("%s changed source: %v", c.Name, err)
			}
			cases = append(cases, c)
		}
	}
	full, err := community.PackSBA(b)
	if err != nil {
		return nil, err
	}
	bare, err := community.PackSBA(bareBundle(b))
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "sba-model-js")
	if err = os.WriteFile(path, full, 0600); err != nil {
		return nil, err
	}
	cases = append(cases, Case{Name: "sba-model-js", Kind: "bar", SourceBytes: len(b.Detail.SBA.ProviderSource), RuntimeSourceBytes: len(b.Detail.Source), WithoutPreviewsBytes: len(bare), WithPreviewsBytes: len(full), path: path, packaged: true})
	return cases, nil
}

func samePNG(a, b []byte) error {
	i, e := png.Decode(bytes.NewReader(a))
	if e != nil {
		return e
	}
	j, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return e
	}
	if i.Bounds() != j.Bounds() {
		return fmt.Errorf("preview bounds changed")
	}
	for y := i.Bounds().Min.Y; y < i.Bounds().Max.Y; y++ {
		for x := i.Bounds().Min.X; x < i.Bounds().Max.X; x++ {
			if !reflect.DeepEqual(i.At(x, y), j.At(x, y)) {
				return fmt.Errorf("preview pixel differs")
			}
		}
	}
	return nil
}

func compression(b community.WidgetBundle) (map[string]sbapreview.SizeChange, error) {
	var raw bytes.Buffer
	// Deliberately unoptimized, small synthetic image with transparency.
	image := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			image.SetNRGBA(x, y, color.NRGBA{uint8(x % 255), uint8(y), 100, uint8((x % 3) * 120)})
		}
	}
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&raw, image); err != nil {
		return nil, err
	}
	report := map[string]sbapreview.SizeChange{}
	for name, bundle := range map[string]community.WidgetBundle{"existing-waterlog-previews": b, "uncompressed-synthetic-png": {Detail: b.Detail, PreviewLight: raw.Bytes(), PreviewDark: raw.Bytes()}} {
		payload, stats, err := sbapreview.PackCompact(bundle)
		if err != nil {
			return nil, err
		}
		packed, err := community.OpenComponentPackage(payload)
		if err != nil {
			return nil, err
		}
		if err = samePNG(bundle.PreviewLight, packed.PreviewLight); err != nil {
			return nil, err
		}
		if err = samePNG(bundle.PreviewDark, packed.PreviewDark); err != nil {
			return nil, err
		}
		report[name] = stats
	}
	return report, nil
}
func execute(example string, n int) (Report, error) {
	b, err := community.ReadSBADir(os.DirFS(example))
	if err != nil {
		return Report{}, err
	}
	// Never run a caller-supplied application component. Only the pinned
	// synthetic source and IR from the checked-in fixture are measured.
	if b.Detail.SBA == nil || b.Detail.SBA.Manifest.ID != "waterlog-example" {
		return Report{}, fmt.Errorf("expected Waterlog example")
	}
	// Preserve unmodified real example for image-size comparison. The timing
	// fixtures share a fixed pure local model provider.
	original := b
	modelContent := *b.Detail.SBA
	b.Detail.SBA = &modelContent
	b.Detail.SBA.ProviderSource = `function model(env){const cupMl=Number((env.inputs||{}).cupMl||250),cups=3;return {cups,cupMl,amount:cups*cupMl,goal:1000}}`
	b.Detail.Source, err = b.Detail.SBA.Definition.BarSource(b.Detail.SBA.Manifest.ID, b.Detail.SBA.Manifest.Name, b.Detail.SBA.Manifest.Version, b.Detail.SBA.ProviderSource)
	if err != nil {
		return Report{}, err
	}
	_, want, w, err := bar.CheckRender(legacyBar, "en")
	if err != nil || len(w) > 0 {
		return Report{}, fmt.Errorf("reference fixture: %v %v", err, w)
	}
	_, model, w, err := bar.CheckRender(b.Detail.Source, "en")
	if err != nil || len(w) > 0 {
		return Report{}, fmt.Errorf("model fixture: %v %v", err, w)
	}
	if err = assertBAR(model, want); err != nil {
		return Report{}, err
	}
	dir, err := os.MkdirTemp("", "sba-bench-")
	if err != nil {
		return Report{}, err
	}
	defer os.RemoveAll(dir)
	cases, err := buildCases(dir, b)
	if err != nil {
		return Report{}, err
	}
	all := make([]samples, len(cases))
	for i := range cases {
		// Prewarm process globals and the OS page cache without recording this
		// run. Every measured cold sample still clears both compile caches.
		if err := measureCold(cases[i], samples{}, want); err != nil {
			return Report{}, err
		}
		all[i] = samples{}
	}
	// Rotate the start case every round to distribute scheduling/temperature drift.
	for round := 0; round < n; round++ {
		for i := range cases {
			j := (i + round) % len(cases)
			if err = measureCold(cases[j], all[j], want); err != nil {
				return Report{}, fmt.Errorf("%s: %w", cases[j].Name, err)
			}
			if err = presentationTimes(cases[j], all[j]); err != nil {
				return Report{}, fmt.Errorf("%s: %w", cases[j].Name, err)
			}
		}
	}
	report := Report{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, GoVersion: runtime.Version(), NumCPU: runtime.NumCPU(), GOMAXPROCS: runtime.GOMAXPROCS(0), Samples: n}
	for i, c := range cases {
		if err = measureWarm(c, all[i], want, n); err != nil {
			return Report{}, fmt.Errorf("%s: %w", c.Name, err)
		}
		stages := map[string]Stats{}
		for k, v := range all[i] {
			stages[k] = summary(v)
		}
		report.Cases = append(report.Cases, Result{Case: c, Stages: stages})
	}
	report.PreviewOptimization, err = compression(original)
	return report, err
}
func main() {
	n := flag.Int("n", 40, "samples per case/stage")
	example := flag.String("example", "examples/sba/waterlog", "checked-in Waterlog fixture directory")
	flag.Parse()
	if *n < 1 {
		fmt.Fprintln(os.Stderr, "n must be positive")
		os.Exit(1)
	}
	r, err := execute(*example, *n)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err = enc.Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
