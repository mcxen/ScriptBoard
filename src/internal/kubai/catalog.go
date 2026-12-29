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

// packedRow records the byte range [start, end) of one TSV row inside packed.
// It contains no pointers so the Go GC never scans the 6,431-row catalog.
type packedRow struct {
	start uint32
	end   uint32
}

type compactCatalog struct {
	rows       []packedRow
	slots      []uint32 // open-addressing hash table: 0 = empty, idx+1 = index into rows
	mask       uint32
	colorStart int // first row index whose variant == "color"
}

const (
	fnvOffset64 = 14695981039346656037
	fnvPrime64  = 1099511628211
)

func hashVariantName(variant, name string) uint64 {
	var h uint64 = fnvOffset64
	for i := 0; i < len(variant); i++ {
		h ^= uint64(variant[i])
		h *= fnvPrime64
	}
	h ^= '\t'
	h *= fnvPrime64
	for i := 0; i < len(name); i++ {
		h ^= uint64(name[i])
		h *= fnvPrime64
	}
	return h
}

func rowVariantName(row string) (variant, name, rest string) {
	t1 := strings.IndexByte(row, '\t')
	if t1 < 0 {
		return row, "", ""
	}
	variant = row[:t1]
	rem := row[t1+1:]
	t2 := strings.IndexByte(rem, '\t')
	if t2 < 0 {
		return variant, rem, ""
	}
	return variant, rem[:t2], rem[t2+1:]
}

func rowMatches(row, variant, name string) bool {
	if len(row) <= len(variant)+1+len(name) {
		return false
	}
	return row[:len(variant)] == variant &&
		row[len(variant)] == '\t' &&
		row[len(variant)+1:len(variant)+1+len(name)] == name &&
		row[len(variant)+1+len(name)] == '\t'
}

var catalog = sync.OnceValue(func() *compactCatalog {
	rowCount := strings.Count(packed, "\n")
	if len(packed) > 0 && packed[len(packed)-1] != '\n' {
		rowCount++
	}
	size := uint32(16)
	for int(size) < rowCount*2 {
		size <<= 1
	}
	c := &compactCatalog{
		rows:       make([]packedRow, 0, rowCount),
		slots:      make([]uint32, size),
		mask:       size - 1,
		colorStart: -1,
	}
	pos := 0
	n := len(packed)
	for pos < n {
		nl := strings.IndexByte(packed[pos:], '\n')
		var end int
		if nl < 0 {
			end = n
		} else {
			end = pos + nl
		}
		if end > pos {
			row := packed[pos:end]
			variant, name, _ := rowVariantName(row)
			idx := len(c.rows)
			c.rows = append(c.rows, packedRow{start: uint32(pos), end: uint32(end)})
			if c.colorStart < 0 && variant == "color" {
				c.colorStart = idx
			}
			slot := uint32(hashVariantName(variant, name)) & c.mask
			for c.slots[slot] != 0 {
				slot = (slot + 1) & c.mask
			}
			c.slots[slot] = uint32(idx + 1)
		}
		if nl < 0 {
			break
		}
		pos = end + 1
	}
	return c
})

func (c *compactCatalog) findRow(variant, name string) (string, bool) {
	if variant == "" || name == "" {
		return "", false
	}
	slot := uint32(hashVariantName(variant, name)) & c.mask
	for {
		entry := c.slots[slot]
		if entry == 0 {
			return "", false
		}
		r := c.rows[entry-1]
		row := packed[r.start:r.end]
		if rowMatches(row, variant, name) {
			return row, true
		}
		slot = (slot + 1) & c.mask
	}
}

type familyGroup struct {
	blob  string
	icons layered.Family
}

var (
	loadedMu       sync.RWMutex
	loadedDefs     = map[string]*definition{}
	loadedFamilies = map[string]*familyGroup{}
)

func parseLookupQuery(raw, variant string) (resolvedVariant, name string, ok bool) {
	name, ok = strings.CutPrefix(strings.TrimSpace(raw), "kubai:")
	if !ok || name == "" {
		return "", "", false
	}
	if prefix, rest, found := strings.Cut(name, ":"); found {
		variant, name = prefix, rest
	}
	if variant == "soft" {
		variant = "color"
	}
	if variant == "family" {
		return "", "", false
	}
	return variant, name, name != ""
}

func resolveRow(raw, variant string) (matchedVariant, name, row string, ok bool) {
	variant, name, valid := parseLookupQuery(raw, variant)
	if !valid {
		return "", "", "", false
	}
	cat := catalog()
	if variant != "" {
		if r, found := cat.findRow(variant, name); found {
			return variant, name, r, true
		}
		return "", "", "", false
	}
	for _, style := range []string{"line", "duotone", "color"} {
		if r, found := cat.findRow(style, name); found {
			return style, name, r, true
		}
	}
	return "", "", "", false
}

func lookup(raw, variant string) *definition {
	matchedVariant, name, row, ok := resolveRow(raw, variant)
	if !ok {
		return nil
	}
	key := matchedVariant + ":" + name
	loadedMu.RLock()
	if def := loadedDefs[key]; def != nil {
		loadedMu.RUnlock()
		return def
	}
	loadedMu.RUnlock()

	_, _, rest := rowVariantName(row)
	loadedMu.Lock()
	defer loadedMu.Unlock()
	if def := loadedDefs[key]; def != nil {
		return def
	}
	item := &definition{Entry: Entry{Name: name, Variant: matchedVariant}}
	if matchedVariant == "color" {
		t1 := strings.IndexByte(rest, '\t')
		famKey := rest
		if t1 >= 0 {
			famKey = rest[:t1]
			tail := rest[t1+1:]
			if t2 := strings.IndexByte(tail, '\t'); t2 >= 0 {
				item.Label, item.Category = tail[:t2], tail[t2+1:]
			} else {
				item.Label = tail
			}
		}
		grp := loadedFamilies[famKey]
		if grp == nil {
			famRow, found := catalog().findRow("family", famKey)
			if !found {
				return nil
			}
			_, _, famBlob := rowVariantName(famRow)
			grp = &familyGroup{blob: famBlob}
			loadedFamilies[famKey] = grp
		}
		item.blob = grp.blob
		item.family = &grp.icons
	} else {
		item.blob = rest
		item.flat = &flat.Icon{}
	}
	loadedDefs[key] = item
	return item
}

func Has(name string) bool {
	_, _, _, ok := resolveRow(name, "")
	return ok
}

func Search(query, variant, category string) []Entry {
	query = strings.ToLower(strings.TrimSpace(query))
	query = strings.TrimPrefix(query, "kubai:")
	if prefix, rest, ok := strings.Cut(query, ":"); ok {
		variant, query = prefix, rest
	}
	if variant == "soft" {
		variant = "color"
	}
	cat := catalog()

	// Collect label/category from color rows only when searching line/duotone/all.
	var colorMeta map[string][2]string
	if variant != "color" && cat.colorStart >= 0 {
		colorMeta = make(map[string][2]string, len(cat.rows)-cat.colorStart)
		for i := cat.colorStart; i < len(cat.rows); i++ {
			r := cat.rows[i]
			v, name, rest := rowVariantName(packed[r.start:r.end])
			if v != "color" {
				continue
			}
			t1 := strings.IndexByte(rest, '\t')
			if t1 < 0 {
				continue
			}
			tail := rest[t1+1:]
			t2 := strings.IndexByte(tail, '\t')
			if t2 >= 0 {
				colorMeta[name] = [2]string{tail[:t2], tail[t2+1:]}
			} else {
				colorMeta[name] = [2]string{tail, ""}
			}
		}
	}

	result := []Entry{}
	startIdx := 0
	if variant == "color" && cat.colorStart >= 0 {
		startIdx = cat.colorStart
	}
	for i := startIdx; i < len(cat.rows); i++ {
		r := cat.rows[i]
		v, name, rest := rowVariantName(packed[r.start:r.end])
		if v == "family" {
			continue
		}
		if variant != "" && v != variant {
			continue
		}
		var label, catName string
		if v == "color" {
			if t1 := strings.IndexByte(rest, '\t'); t1 >= 0 {
				tail := rest[t1+1:]
				if t2 := strings.IndexByte(tail, '\t'); t2 >= 0 {
					label, catName = tail[:t2], tail[t2+1:]
				} else {
					label = tail
				}
			}
		} else if cm, ok := colorMeta[name]; ok {
			label, catName = cm[0], cm[1]
		}
		if category != "" && category != catName {
			continue
		}
		if query != "" && !strings.Contains(name, query) && !strings.Contains(label, query) {
			continue
		}
		result = append(result, Entry{
			Name:     "kubai:" + v + ":" + name,
			Variant:  v,
			Label:    label,
			Category: catName,
		})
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
