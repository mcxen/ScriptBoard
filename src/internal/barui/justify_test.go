package barui

import (
	"testing"

	mygostyle "github.com/egoist/mygo/style"

	"scriptboard/src/internal/bar"
)

func TestJustifyPropPrecedence(t *testing.T) {
	cases := []struct {
		name  string
		props map[string]any
		want  string
		ok    bool
	}{
		{"justify wins", map[string]any{"justify": "center", "justifyContent": "space-between"}, "center", true},
		{"blank justify falls back", map[string]any{"justify": "  ", "justifyContent": "space-around"}, "space-around", true},
		{"justifyContent fallback", map[string]any{"justifyContent": "space-evenly"}, "space-evenly", true},
		{"both absent", map[string]any{}, "", false},
		{"nil props", nil, "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := justifyProp(c.props)
			if ok != c.ok || got != c.want {
				t.Fatalf("justifyProp = (%q,%v), want (%q,%v)", got, ok, c.want, c.ok)
			}
		})
	}
}

func TestParseJustifyAliases(t *testing.T) {
	cases := []struct {
		in   string
		want mygostyle.Alignment
	}{
		{"space-between", mygostyle.SpaceBetween},
		{"spaceBetween", mygostyle.SpaceBetween},
		{"SPACE-BETWEEN", mygostyle.SpaceBetween},
		{"space-around", mygostyle.SpaceAround},
		{"spaceAround", mygostyle.SpaceAround},
		{"space-evenly", mygostyle.SpaceEvenly},
		{"spaceEvenly", mygostyle.SpaceEvenly},
		{"flex-start", mygostyle.Start},
		{"start", mygostyle.Start},
		{"flex-end", mygostyle.End},
		{"end", mygostyle.End},
		{"center", mygostyle.Center},
	}
	for _, c := range cases {
		got, ok := parseJustify(c.in)
		if !ok || got != c.want {
			t.Errorf("parseJustify(%q) = (%v,%v), want %v", c.in, got, ok, c.want)
		}
	}
	if _, ok := parseJustify("not-a-value"); ok {
		t.Error("unknown justify should not parse")
	}
}

func TestRenderJustifyContentAliases(t *testing.T) {
	// justifyContent (React-style) and kebab/camel space aliases must render
	// without error through Column/Row/Scroll inner columns.
	build := func(justifyKey, value string) bar.Snapshot {
		return bar.Snapshot{
			Tray: &bar.TraySpec{Title: "J"},
			Panel: &bar.Node{
				Type: "Column",
				Props: map[string]any{
					"preferredWidth": float64(280),
					"justifyContent": value,
				},
				Children: []*bar.Node{
					{Type: "Row", Props: map[string]any{justifyKey: value},
						Children: []*bar.Node{
							{Type: "Text", Text: "A"},
							{Type: "Text", Text: "B"},
						}},
					{Type: "Scroll", Props: map[string]any{"height": float64(60), "justify": "space-evenly"},
						Children: []*bar.Node{
							{Type: "Text", Text: "scroll-a"},
							{Type: "Text", Text: "scroll-b"},
						}},
				},
			},
		}
	}
	for _, value := range []string{"space-between", "spaceAround", "space-evenly", "flex-start", "flex-end", "center"} {
		for _, key := range []string{"justify", "justifyContent"} {
			res, err := RenderPreview(build(key, value), PreviewOptions{Dark: true, Scale: 1})
			if err != nil {
				t.Fatalf("RenderPreview %s=%s: %v", key, value, err)
			}
			if len(res.PNG) == 0 {
				t.Fatalf("empty PNG for %s=%s", key, value)
			}
		}
	}
}
