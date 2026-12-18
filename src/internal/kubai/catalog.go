package kubai

import (
	_ "embed"
	"sort"
	"strings"
	"sync"

	"scriptboard/src/internal/kubai/internal/flat"
	"scriptboard/src/internal/kubai/internal/layered"
)

//go:embed icons.tsv
var packed string

type Entry struct {
	Name     string `json:"name"`
	Variant  string `json:"variant"`
	Label    string `json:"label,omitempty"`
	Category string `json:"category,omitempty"`
}

type definition struct {
	Entry
	blob   string
	flat   *flat.Icon
	family *layered.Family
}

var index = sync.OnceValue(func() map[string]*definition {
	type group struct {
		blob  string
		icons layered.Family
	}
	families := make(map[string]*group)
	items := make(map[string]*definition)
	for row := range strings.Lines(packed) {
		fields := strings.Split(strings.TrimSuffix(row, "\n"), "\t")
		variant, name, data := fields[0], fields[1], fields[2]
		item := &definition{Entry: Entry{Name: name, Variant: variant}, blob: data}
		switch variant {
		case "family":
			families[name] = &group{blob: data}
			continue
		case "color":
			group := families[data]
			item.blob, item.family = group.blob, &group.icons
			item.Label, item.Category = fields[3], fields[4]
			for _, other := range []string{"line", "duotone"} {
				if entry := items[other+":"+name]; entry != nil {
					entry.Label, entry.Category = item.Label, item.Category
				}
			}
		default:
			item.flat = &flat.Icon{}
		}
		items[variant+":"+name] = item
	}
	return items
})

func lookup(raw, variant string) *definition {
	name, ok := strings.CutPrefix(strings.TrimSpace(raw), "kubai:")
	if !ok || name == "" {
		return nil
	}
	if prefix, rest, found := strings.Cut(name, ":"); found {
		variant, name = prefix, rest
	}
	if variant == "soft" {
		variant = "color"
	}
	if variant != "" {
		return index()[variant+":"+name]
	}
	for _, style := range []string{"line", "duotone", "color"} {
		if item := index()[style+":"+name]; item != nil {
			return item
		}
	}
	return nil
}

func Has(name string) bool { return lookup(name, "") != nil }

func Search(query, variant, category string) []Entry {
	query = strings.ToLower(strings.TrimSpace(query))
	query = strings.TrimPrefix(query, "kubai:")
	if prefix, rest, ok := strings.Cut(query, ":"); ok {
		variant, query = prefix, rest
	}
	if variant == "soft" {
		variant = "color"
	}
	result := []Entry{}
	for _, item := range index() {
		if variant != "" && item.Variant != variant || category != "" && category != item.Category {
			continue
		}
		if query != "" && !strings.Contains(item.Name, query) && !strings.Contains(item.Label, query) {
			continue
		}
		entry := item.Entry
		entry.Name = "kubai:" + entry.Variant + ":" + entry.Name
		result = append(result, entry)
	}
	sort.Slice(result, func(left, right int) bool {
		first, second := result[left], result[right]
		firstName := strings.TrimPrefix(first.Name, "kubai:"+first.Variant+":")
		secondName := strings.TrimPrefix(second.Name, "kubai:"+second.Variant+":")
		if (firstName == query) != (secondName == query) {
			return firstName == query
		}
		if firstName != secondName {
			return firstName < secondName
		}
		return first.Variant > second.Variant
	})
	return result
}
