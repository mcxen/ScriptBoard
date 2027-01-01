package barui

import (
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
)

// qrMatrix holds a square boolean QR code symbol (true = dark module).
type qrMatrix struct {
	size int
	mods []bool
}

func (m qrMatrix) at(x, y int) bool {
	if x < 0 || y < 0 || x >= m.size || y >= m.size {
		return false
	}
	return m.mods[y*m.size+x]
}

type qrECLevel int

const (
	qrECL qrECLevel = iota
	qrECM
)

type qrVersionSpec struct {
	version  int
	ecPerBlk int
	g1Blocks int
	g1DataCW int
	g2Blocks int
	g2DataCW int
	alignPos []int
}

func (s qrVersionSpec) totalDataCW() int {
	return s.g1Blocks*s.g1DataCW + s.g2Blocks*s.g2DataCW
}

// ISO/IEC 18004 EC block tables for Versions 1..10 (Level L and Level M).
var qrSpecsL = []qrVersionSpec{
	{1, 7, 1, 19, 0, 0, nil},
	{2, 10, 1, 34, 0, 0, []int{6, 18}},
	{3, 15, 1, 55, 0, 0, []int{6, 22}},
	{4, 20, 1, 80, 0, 0, []int{6, 26}},
	{5, 26, 1, 108, 0, 0, []int{6, 30}},
	{6, 18, 2, 68, 0, 0, []int{6, 34}},
	{7, 20, 2, 78, 0, 0, []int{6, 22, 38}},
	{8, 24, 2, 97, 0, 0, []int{6, 24, 42}},
	{9, 30, 2, 116, 0, 0, []int{6, 26, 46}},
	{10, 18, 2, 68, 2, 69, []int{6, 28, 50}},
}

var qrSpecsM = []qrVersionSpec{
	{1, 10, 1, 16, 0, 0, nil},
	{2, 16, 1, 28, 0, 0, []int{6, 18}},
	{3, 26, 1, 44, 0, 0, []int{6, 22}},
	{4, 18, 2, 32, 0, 0, []int{6, 26}},
	{5, 24, 2, 43, 0, 0, []int{6, 30}},
	{6, 16, 4, 27, 0, 0, []int{6, 34}},
	{7, 18, 4, 31, 0, 0, []int{6, 22, 38}},
	{8, 22, 2, 38, 2, 39, []int{6, 24, 42}},
	{9, 22, 3, 36, 2, 37, []int{6, 26, 46}},
	{10, 26, 4, 43, 1, 44, []int{6, 28, 50}},
}

// GF(256) lookup tables with primitive polynomial x^8 + x^4 + x^3 + x^2 + 1 (0x11D).
var (
	qrGFExp [512]byte
	qrGFLog [256]byte
)

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		qrGFExp[i] = byte(x)
		qrGFLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	for i := 255; i < 512; i++ {
		qrGFExp[i] = qrGFExp[i-255]
	}
}

func qrGFMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return qrGFExp[int(qrGFLog[a])+int(qrGFLog[b])]
}

func qrRSGenerator(degree int) []byte {
	gen := []byte{1}
	for i := 0; i < degree; i++ {
		next := make([]byte, len(gen)+1)
		factor := qrGFExp[i]
		for j := range gen {
			next[j] ^= gen[j]
			next[j+1] ^= qrGFMul(gen[j], factor)
		}
		gen = next
	}
	return gen
}

func qrRSRemainder(data []byte, ecLen int) []byte {
	gen := qrRSGenerator(ecLen)
	rem := make([]byte, ecLen)
	for _, b := range data {
		factor := b ^ rem[0]
		copy(rem, rem[1:])
		rem[ecLen-1] = 0
		if factor != 0 {
			for i := 0; i < ecLen; i++ {
				rem[i] ^= qrGFMul(gen[i+1], factor)
			}
		}
	}
	return rem
}

type qrBitBuf struct {
	bits []bool
}

func (b *qrBitBuf) appendBits(val uint32, length int) {
	for i := length - 1; i >= 0; i-- {
		b.bits = append(b.bits, (val>>uint(i))&1 != 0)
	}
}

type qrCacheKey struct {
	text  string
	level qrECLevel
}

var (
	qrCacheMu sync.RWMutex
	qrCache   = map[qrCacheKey]qrMatrix{}
)

func encodeQR(text string, level qrECLevel) (qrMatrix, bool) {
	key := qrCacheKey{text: text, level: level}
	qrCacheMu.RLock()
	if m, ok := qrCache[key]; ok {
		qrCacheMu.RUnlock()
		return m, true
	}
	qrCacheMu.RUnlock()

	m, ok := encodeQRUncached(text, level)
	if !ok {
		return qrMatrix{}, false
	}
	qrCacheMu.Lock()
	if len(qrCache) >= 64 {
		qrCache = make(map[qrCacheKey]qrMatrix, 16)
	}
	qrCache[key] = m
	qrCacheMu.Unlock()
	return m, true
}

func encodeQRUncached(text string, level qrECLevel) (qrMatrix, bool) {
	data := []byte(text)
	specs := qrSpecsL
	if level == qrECM {
		specs = qrSpecsM
	}

	var spec qrVersionSpec
	found := false
	for _, s := range specs {
		countBits := 8
		if s.version >= 10 {
			countBits = 16
		}
		capBytes := (s.totalDataCW()*8 - 4 - countBits) / 8
		if len(data) <= capBytes {
			spec = s
			found = true
			break
		}
	}
	if !found {
		// Truncate gracefully to Version 10 capacity rather than failing visually.
		spec = specs[len(specs)-1]
		maxBytes := (spec.totalDataCW()*8 - 4 - 16) / 8
		if len(data) > maxBytes {
			data = data[:maxBytes]
		}
	}

	// Build data bit stream (Byte mode: 0100).
	var bb qrBitBuf
	bb.appendBits(0x4, 4)
	countBits := 8
	if spec.version >= 10 {
		countBits = 16
	}
	bb.appendBits(uint32(len(data)), countBits)
	for _, by := range data {
		bb.appendBits(uint32(by), 8)
	}

	totalDataBits := spec.totalDataCW() * 8
	termLen := totalDataBits - len(bb.bits)
	if termLen > 4 {
		termLen = 4
	}
	if termLen > 0 {
		bb.appendBits(0, termLen)
	}
	for len(bb.bits)%8 != 0 {
		bb.bits = append(bb.bits, false)
	}

	dataCW := make([]byte, spec.totalDataCW())
	for i := 0; i < len(bb.bits)/8 && i < len(dataCW); i++ {
		var by byte
		for bit := 0; bit < 8; bit++ {
			if bb.bits[i*8+bit] {
				by |= 1 << uint(7-bit)
			}
		}
		dataCW[i] = by
	}
	padBytes := [2]byte{0xEC, 0x11}
	for i, p := len(bb.bits)/8, 0; i < len(dataCW); i, p = i+1, p+1 {
		dataCW[i] = padBytes[p%2]
	}

	// Split into blocks, compute RS EC, and interleave.
	numBlocks := spec.g1Blocks + spec.g2Blocks
	dataBlocks := make([][]byte, 0, numBlocks)
	ecBlocks := make([][]byte, 0, numBlocks)
	offset := 0
	for i := 0; i < spec.g1Blocks; i++ {
		blk := dataCW[offset : offset+spec.g1DataCW]
		offset += spec.g1DataCW
		dataBlocks = append(dataBlocks, blk)
		ecBlocks = append(ecBlocks, qrRSRemainder(blk, spec.ecPerBlk))
	}
	for i := 0; i < spec.g2Blocks; i++ {
		blk := dataCW[offset : offset+spec.g2DataCW]
		offset += spec.g2DataCW
		dataBlocks = append(dataBlocks, blk)
		ecBlocks = append(ecBlocks, qrRSRemainder(blk, spec.ecPerBlk))
	}

	maxDataLen := spec.g1DataCW
	if spec.g2DataCW > maxDataLen {
		maxDataLen = spec.g2DataCW
	}
	interleaved := make([]byte, 0, spec.totalDataCW()+numBlocks*spec.ecPerBlk)
	for i := 0; i < maxDataLen; i++ {
		for _, blk := range dataBlocks {
			if i < len(blk) {
				interleaved = append(interleaved, blk[i])
			}
		}
	}
	for i := 0; i < spec.ecPerBlk; i++ {
		for _, blk := range ecBlocks {
			interleaved = append(interleaved, blk[i])
		}
	}

	size := spec.version*4 + 17
	baseMods := make([]bool, size*size)
	isFunc := make([]bool, size*size)

	setFunc := func(x, y int, dark bool) {
		if x < 0 || y < 0 || x >= size || y >= size {
			return
		}
		baseMods[y*size+x] = dark
		isFunc[y*size+x] = true
	}

	// Finder patterns + separators.
	drawFinder := func(cx, cy int) {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				dist := dx
				if dist < 0 {
					dist = -dist
				}
				ad := dy
				if ad < 0 {
					ad = -ad
				}
				if ad > dist {
					dist = ad
				}
				dark := dist != 2 && dist != 4
				setFunc(cx+dx, cy+dy, dark)
			}
		}
	}
	drawFinder(3, 3)
	drawFinder(size-4, 3)
	drawFinder(3, size-4)

	// Timing patterns.
	for i := 8; i < size-8; i++ {
		setFunc(i, 6, i%2 == 0)
		setFunc(6, i, i%2 == 0)
	}

	// Alignment patterns.
	for _, ay := range spec.alignPos {
		for _, ax := range spec.alignPos {
			if (ax == 6 && ay == 6) || (ax == 6 && ay == size-7) || (ax == size-7 && ay == 6) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					dist := dx
					if dist < 0 {
						dist = -dist
					}
					ad := dy
					if ad < 0 {
						ad = -ad
					}
					if ad > dist {
						dist = ad
					}
					setFunc(ax+dx, ay+dy, dist != 1)
				}
			}
		}
	}

	// Reserve format info areas and dark module.
	for i := 0; i <= 8; i++ {
		if i != 6 {
			setFunc(8, i, false)
			setFunc(i, 8, false)
		}
	}
	for i := 0; i < 8; i++ {
		setFunc(size-1-i, 8, false)
		setFunc(8, size-1-i, false)
	}
	setFunc(8, size-8, true)

	// Version info (V7..V10).
	if spec.version >= 7 {
		vBits := qrVersionBits(spec.version)
		for i := 0; i < 18; i++ {
			bit := (vBits>>uint(i))&1 != 0
			a := size - 11 + i%3
			b := i / 3
			setFunc(a, b, bit)
			setFunc(b, a, bit)
		}
	}

	// Place interleaved data + EC bits in zigzag columns.
	bitIdx := 0
	totalBits := len(interleaved) * 8
	upward := true
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < size; vert++ {
			y := vert
			if upward {
				y = size - 1 - vert
			}
			for j := 0; j < 2; j++ {
				x := right - j
				if isFunc[y*size+x] {
					continue
				}
				dark := false
				if bitIdx < totalBits {
					dark = (interleaved[bitIdx/8]>>uint(7-bitIdx%8))&1 != 0
					bitIdx++
				}
				baseMods[y*size+x] = dark
			}
		}
		upward = !upward
	}

	// Evaluate all 8 masks and pick the lowest penalty.
	bestMask := 0
	bestPenalty := math.MaxInt32
	var bestMods []bool

	for mask := 0; mask < 8; mask++ {
		cand := make([]bool, len(baseMods))
		copy(cand, baseMods)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				if isFunc[y*size+x] {
					continue
				}
				if qrMaskCond(mask, x, y) {
					cand[y*size+x] = !cand[y*size+x]
				}
			}
		}
		qrWriteFormatBits(cand, size, level, mask)
		pen := qrPenaltyScore(cand, size)
		if pen < bestPenalty {
			bestPenalty = pen
			bestMask = mask
			bestMods = cand
		}
	}
	_ = bestMask
	return qrMatrix{size: size, mods: bestMods}, true
}

func qrMaskCond(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return (x*y)%2+(x*y)%3 == 0
	case 6:
		return ((x*y)%2+(x*y)%3)%2 == 0
	default:
		return ((x+y)%2+(x*y)%3)%2 == 0
	}
}

func qrFormatBits(level qrECLevel, mask int) uint32 {
	ecBits := uint32(1) // Level L = 01
	if level == qrECM {
		ecBits = 0 // Level M = 00
	}
	data := (ecBits << 3) | uint32(mask&7)
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	return ((data << 10) | rem) ^ 0x5412
}

func qrVersionBits(ver int) uint32 {
	rem := uint32(ver)
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	return (uint32(ver) << 12) | rem
}

func qrWriteFormatBits(mods []bool, size int, level qrECLevel, mask int) {
	bits := qrFormatBits(level, mask)
	// Around top-left finder
	for i := 0; i <= 5; i++ {
		mods[i*size+8] = (bits>>uint(i))&1 != 0
	}
	mods[7*size+8] = (bits>>6)&1 != 0
	mods[8*size+8] = (bits>>7)&1 != 0
	mods[8*size+7] = (bits>>8)&1 != 0
	for i := 9; i < 15; i++ {
		mods[8*size+(14-i)] = (bits>>uint(i))&1 != 0
	}
	// Top-right and bottom-left copies
	for i := 0; i < 8; i++ {
		mods[8*size+(size-1-i)] = (bits>>uint(i))&1 != 0
	}
	for i := 8; i < 15; i++ {
		mods[(size-15+i)*size+8] = (bits>>uint(i))&1 != 0
	}
	mods[(size-8)*size+8] = true
}

func qrPenaltyScore(mods []bool, size int) int {
	score := 0
	// Rule 1: adjacent runs >= 5
	for y := 0; y < size; y++ {
		runColor := mods[y*size]
		runLen := 1
		for x := 1; x < size; x++ {
			if mods[y*size+x] == runColor {
				runLen++
			} else {
				if runLen >= 5 {
					score += runLen - 2
				}
				runColor = mods[y*size+x]
				runLen = 1
			}
		}
		if runLen >= 5 {
			score += runLen - 2
		}
	}
	for x := 0; x < size; x++ {
		runColor := mods[x]
		runLen := 1
		for y := 1; y < size; y++ {
			if mods[y*size+x] == runColor {
				runLen++
			} else {
				if runLen >= 5 {
					score += runLen - 2
				}
				runColor = mods[y*size+x]
				runLen = 1
			}
		}
		if runLen >= 5 {
			score += runLen - 2
		}
	}
	// Rule 2: 2x2 blocks
	for y := 0; y < size-1; y++ {
		for x := 0; x < size-1; x++ {
			c := mods[y*size+x]
			if c == mods[y*size+x+1] && c == mods[(y+1)*size+x] && c == mods[(y+1)*size+x+1] {
				score += 3
			}
		}
	}
	return score
}

func renderQRCode(n *bar.Node, th Theme, opts RenderOptions, st renderState) {
	props := n.Props
	baseTh := st.themeFor(th)

	val, _ := PropString(props, "value")
	if strings.TrimSpace(val) == "" {
		val = "ScriptBoard"
	}

	size := float32(104)
	if sv, ok := PropFloat(props, "size"); ok && sv >= 48 {
		size = sv
	}
	radius := float32(0)
	if rv, ok := PropFloat(props, "radius"); ok && rv >= 0 {
		radius = rv
	}
	quiet := 2
	if qv, ok := PropFloat(props, "quietZone"); ok && qv >= 0 && qv <= 6 {
		quiet = int(qv)
	}
	invert := propBool(props, "invert", false)

	level := qrECL
	if ecStr, ok := PropString(props, "ec"); ok && strings.EqualFold(strings.TrimSpace(ecStr), "M") {
		level = qrECM
	}

	fg := style.Hex("#141312")
	bg := style.Hex("#FFFFFF")
	if invert {
		fg = style.Hex("#F5F4F0")
		bg = style.Hex("#141312")
	}
	if fgStr, ok := PropString(props, "fg"); ok && strings.TrimSpace(fgStr) != "" {
		fg = baseTh.Color(fgStr, fg)
	}
	if bgStr, ok := PropString(props, "bg"); ok && strings.TrimSpace(bgStr) != "" {
		bg = baseTh.Color(bgStr, bg)
	}

	mat, ok := encodeQR(val, level)
	if !ok {
		return
	}
	res := drawQRCode(mat, size, radius, quiet, fg, bg)
	if n.OnClickID != "" {
		res.Style(style.Cursor(style.CursorPointer)).OnClick(func() {
			opts.fireAction(n.OnClickID)
		})
	}
}

func NativeQRCode(value string, size float32) {
	if mat, ok := encodeQR(value, qrECM); ok {
		drawQRCode(mat, size, 12, 4, style.Hex("#141312"), style.Hex("#FFFFFF"))
	}
}

func drawQRCode(mat qrMatrix, size, radius float32, quiet int, fg, bg style.Color) ui.Element {
	box := ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true))
	if radius > 0 {
		box.Style(style.Radius(radius), style.Overflow(style.Clip))
	}
	return box.Draw(func(pt *ui.Painter, r ui.Rect) {
		if r.W < 24 || r.H < 24 {
			return
		}
		pt.Fill(r, bg, radius)

		totalMods := mat.size + quiet*2
		side := min(r.W, r.H)
		modSize := side / float32(totalMods)
		ox := r.X + (r.W-side)*0.5
		oy := r.Y + (r.H-side)*0.5

		for y := 0; y < mat.size; y++ {
			for x := 0; x < mat.size; x++ {
				if !mat.at(x, y) {
					continue
				}
				x0 := float32(math.Floor(float64(ox + float32(x+quiet)*modSize)))
				y0 := float32(math.Floor(float64(oy + float32(y+quiet)*modSize)))
				x1 := float32(math.Ceil(float64(ox + float32(x+quiet+1)*modSize)))
				y1 := float32(math.Ceil(float64(oy + float32(y+quiet+1)*modSize)))
				pt.Fill(ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}, fg, 0)
			}
		}
	})
}
