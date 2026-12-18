package layered

import "strings"

type Icon struct {
	name, tone string
	tap        bool
	templates  []template
	tracks     []track
}

type Family struct {
	family
}

type Player struct {
	icon   *Icon
	ink    paint
	index  int
	filled template
}

func (group *Family) Player(blob, name, accent string, soft bool) Player {
	return Player{icon: group.icon(blob, name), ink: newPaint(parseHex(accent), soft, ""), index: -1}
}

func (player *Player) Frame(progress float64, returning, active bool) []byte {
	var selected *track
	for index := range player.icon.tracks {
		candidate := &player.icon.tracks[index]
		if candidate.Active == (active && player.icon.tap) && (selected == nil || candidate.Out == returning) {
			selected = candidate
		}
	}
	position := selected.at(progress)
	if player.index != position.t {
		source := player.icon.templates[position.t]
		player.filled = template{Refs: source.Refs, Text: make([]string, len(source.Text))}
		for index, text := range source.Text {
			player.filled.Text[index] = player.ink.fill(text)
		}
		player.index = position.t
	}
	var svg strings.Builder
	svg.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 -3 31 31" width="31" height="31" fill="none">`)
	svg.WriteString(whole(player.filled.render(position.slots)))
	svg.WriteString("</svg>")
	return []byte(svg.String())
}
