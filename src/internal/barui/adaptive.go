package barui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/bar"
)

// ResolveAdaptive selects a single branch of an immutable snapshot. The
// first child is the fallback. Later children override it when both minima
// fit. An unbounded auto-height panel cannot satisfy a height breakpoint.
func ResolveAdaptive(n *bar.Node, width, height float32) *bar.Node {
	for n != nil && n.Type == "Adaptive" {
		var next *bar.Node
		for i := len(n.Children) - 1; i >= 0; i-- {
			child := n.Children[i]
			if child == nil {
				continue
			}
			w, _ := PropFloat(child.Props, "atWidth")
			h, _ := PropFloat(child.Props, "atHeight")
			if i == 0 || w <= width && h <= height {
				next = child
				break
			}
		}
		n = next
	}
	return n
}

// Summary adapts the same record to a glanceable card or a scrolling
// panel/detail. Avoid constructing text elements that cannot fit a card.
func renderSummary(n *bar.Node, th Theme, opts RenderOptions) {
	width := resolveContainerWidth(opts)
	compact := width < 232 || opts.CardHeight > 0 && opts.CardHeight < 144
	padding, gap, size := float32(16), float32(6), float32(30)
	if compact {
		padding, gap, size = 10, 3, 22
	} else if width >= 480 {
		padding, gap, size = 20, 8, 36
	}
	title, _ := PropString(n.Props, "title")
	big, _ := PropString(n.Props, "big")
	sub, _ := PropString(n.Props, "sub")
	ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(padding), s.Gap(gap)).Children(func() {
		room := opts.CardHeight - 2*padding
		line := func(text string, font float32, color s.Color, weight int, extra ...s.Attr) {
			if text == "" {
				return
			}
			attrs := append([]s.Attr{
				s.FontSize(font), s.FontWeight(weight), s.TextColor(color),
				s.MaxWidth(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
			}, extra...)
			ui.Text(text).Style(attrs...)
			room -= font*1.4 + gap
		}
		line(title, 13, th.TextMuted, 550)
		line(big, size, th.Text, 650, s.FontFeatures("tnum"), s.LineHeight(1.15))
		if opts.CardHeight <= 0 || room >= 18 {
			line(sub, 13, th.TextMuted, 400)
		}
		for _, item := range n.Children {
			if opts.CardHeight > 0 && room < 18 {
				break
			}
			if opts.CardHeight > 0 {
				line(item.Text, 13, th.Text, 400)
			} else {
				ui.Text(item.Text).Style(s.FontSize(13), s.TextColor(th.Text), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.LineHeight(1.45))
			}
		}
	})
}
