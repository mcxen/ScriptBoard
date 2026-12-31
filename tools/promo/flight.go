package main

import (
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var streak = shader.MustCompile(`package main

func Fragment(dst vec4, pos vec2) vec4 {
	delta := pos-rectSize()*.5
	axis := vec2(instanceData(0),instanceData(1))
	local := vec2(dot(delta,axis),dot(delta,vec2(-axis.y,axis.x)))
	dist := length(vec2(local.x/instanceData(2),local.y/instanceData(3)))
	color := mix(vec3(.43,.7,1),vec3(1,.63,.31),instanceData(4))
	fade := clamp(1-dist*.33,0,1)
	alpha := instanceData(5)*fade*fade/(1+dist*dist)
	return vec4((color+.35*fade)*alpha,alpha)
}
`)

func flight(painter *ui.Painter, time float64) {
	gain := .59*window(time, -.2, 4.9, .9) + window(time, 23, 27.8, 1.2)
	boost := ease(time, 23.6, 26.1)
	offset := time*.09 + boost*1.3
	random := rand.New(rand.NewPCG(817, 349))
	const count = 4900
	rects := make([]ui.Rect, 0, count)
	data := make([]float32, 0, count*6)
	for range count {
		depth := 1 - math.Mod(random.Float64()+offset, 1)
		angle := random.Float64()*cycle + .18*time + boost*1.34
		radius := (35 + random.Float64()*256) / depth
		level := random.Float64()
		warm := float32(random.IntN(2))
		sine, cosine := math.Sincos(angle)
		vertical := .34 + .66*boost
		left := 640 + cosine*radius
		top := 270 + sine*radius*vertical + (1-boost)*(77+56*math.Sin(.011*left+time+depth*3))
		if left < -60 || left > 1340 || top < -60 || top > 600 {
			continue
		}
		unit := .5 + .44/depth
		trail := unit + boost*radius*.02/depth
		half := float32(trail * 3)
		rects = append(rects, ui.Rect{X: float32(left) - half, Y: float32(top) - half, W: half * 2, H: half * 2})
		alpha := gain * level * level * (1 - ease(depth, .75, 1))
		data = append(data, float32(cosine), float32(sine), float32(trail), float32(unit), warm, float32(alpha))
	}
	streak.DrawInstances(painter, shader.Instances{Rects: rects, Data: data, Stride: 6}, shader.Options{})
}
