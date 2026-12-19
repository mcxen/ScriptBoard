package mirrorcam

import (
	"io"

	"github.com/egoist/mygo/native"
)

//mygo:native
type Preview interface {
	native.View
	io.Closer
	Start(report func(state string), gesture func(dx, dy, scale float64))
	Adjust(zoom, offsetX, offsetY float64, mirrored bool)
}
