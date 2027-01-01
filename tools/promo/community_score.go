package main

import (
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/plugins/render"
)

func communityScore() *render.Sound {
	track := make(mix, 2*rate*communityDuration)
	random := rand.New(rand.NewPCG(119, 451))
	harmony := [][5]int{
		{28, 47, 54, 55, 62}, {24, 43, 52, 59, 62}, {31, 47, 50, 57, 62}, {26, 45, 52, 57, 66},
		{28, 47, 55, 62, 66}, {24, 43, 52, 55, 59}, {21, 45, 52, 59, 60}, {26, 45, 50, 54, 64},
		{24, 43, 50, 55, 64}, {28, 47, 52, 62, 66}, {31, 50, 55, 59, 69}, {26, 45, 54, 62, 64},
		{21, 40, 52, 55, 60}, {24, 43, 52, 59, 67}, {26, 45, 52, 57, 62}, {28, 47, 55, 59, 66},
	}
	for index, chord := range harmony {
		start := float64(index * 3)
		for part, note := range chord {
			for _, side := range []float64{-.71, .71} {
				frequency := pitch(note) * cycle * (1 + .003*side)
				bias := random.Float64() * cycle
				gain := .035
				if part == 0 {
					gain = .112
					bias = 0
				}
				track.event(start-.56, 4.47, side, func(time float64) float64 {
					phase := frequency*time + bias + .032*math.Sin(23*time)
					body := math.Sin(phase) + .32*math.Sin(2*phase) + .13*math.Sin(3*phase) + .063*math.Sin(5*phase)
					return gain * body * window(time, 0, 4.47, 1.35)
				})
			}
		}
		if index >= 1 && index < 15 {
			for step, part := range []int{1, 2, 4, 1, 3, 2, 1, 4, 3, 1, 2, 3} {
				if index < 6 && step%2 == 1 || index >= 12 && step%3 != 0 {
					continue
				}
				at := start + .25*float64(step)
				track.chime(at, chord[part], .45*math.Cos(at*3), .038+.019*math.Cos(at*cycle))
			}
		}
		if index >= 6 && index < 14 {
			for _, offset := range []float64{0, 1, 1.75, 2.5} {
				track.hit(start+offset, .44)
			}
		}
	}
	for index, at := range []float64{.43, 1.54, 3.5, 4.65, 6.23, 8.04, 10.63, 11.52, 13.6, 15.5, 17.2, 19, 20, 22.4, 24.5, 26.2, 29, 31, 32.5, 34, 35.25, 36.47, 38, 40.5, 43, 43.5, 44, 45, 46.17, 46.65} {
		chord := harmony[int(at/3)]
		track.chime(at, chord[2+index%3]+12, .38*math.Sin(at), .079)
	}
	for _, at := range []float64{.32, 4.25, 7.18, 10.6, 16.65, 20, 22.4, 26.2, 29, 32, 34, 35.25, 38, 43, 45} {
		track.hit(at, .94)
		for _, side := range []float64{-.74, .74} {
			var smooth, bass float64
			track.event(at-.84, 1.7, side, func(time float64) float64 {
				level := math.Exp(-math.Abs(time-.81+side*.07) * 5)
				smooth += (random.Float64()*2 - 1 - smooth) * (.04 + .23*level)
				bass += (smooth - bass) * .024
				return (smooth - bass) * level * .18
			})
		}
	}
	for _, at := range []float64{7.18, 10.6, 13.6, 22.4, 24.5, 26.2, 30.75, 35.25} {
		track.event(at, .09, 0, func(time float64) float64 {
			return (.11*math.Sin(time*cycle*1180) + .13*math.Sin(time*cycle*721) + .031*random.NormFloat64()) * math.Exp(-time*108) * min(1, time*1500)
		})
	}
	for _, delay := range []int{11791, 18173, 23479, 31469} {
		for index := delay * 2; index < len(track); index++ {
			track[index] += .121 * track[(index-delay*2)^1]
		}
	}
	pcm := make([]float32, len(track))
	for index, sample := range track {
		time := float64(index/2) / rate
		gain := .81 + .25*window(time, 18, 39, 2) - .38*window(time, 44, 45, .3)
		pcm[index] = float32(.9 * math.Tanh(1.63*gain*sample) * window(time, 0, communityDuration, .69))
	}
	return render.SoundOf(rate, 2, pcm)
}
