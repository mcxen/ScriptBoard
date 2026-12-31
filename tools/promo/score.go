package main

import (
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/plugins/render"
)

const rate = 48000
const cycle = 2 * math.Pi

type mix []float64

func pitch(note int) float64 {
	return 440 * math.Exp2(float64(note-69)/12)
}

func (track mix) event(start, length, pan float64, signal func(float64) float64) {
	left, right := math.Sqrt(1-pan), math.Sqrt(1+pan)
	for index := range int(rate * length) {
		offset := 2 * (index + int(start*rate))
		if offset+1 >= len(track) {
			break
		}
		if offset < 0 {
			continue
		}
		sample := signal(float64(index) / rate)
		track[offset] += sample * left
		track[offset+1] += sample * right
	}
}

func (track mix) hit(at, power float64) {
	track.event(at, 2.3, 0, func(time float64) float64 {
		thud := math.Sin(cycle*(38*time+2.7*(1-math.Exp(-time*36)))) * math.Exp(-time*6.8)
		tail := math.Sin(cycle*36.71*time) * math.Exp(-time*2.8)
		return power * min(1, time*520) * (.42*thud + .17*tail)
	})
}

func (track mix) chime(at float64, note int, pan, power float64) {
	frequency := cycle * pitch(note)
	track.event(at, 2.9, pan, func(time float64) float64 {
		phase := frequency * time
		strike := math.Sin(phase + 1.1*math.Sin(phase*2.005)*math.Exp(-time*13))
		ring := math.Sin(phase*2.004) + .55*math.Sin(phase*4.012)
		return power * min(1, time*220) * math.Exp(-time*2.9) * (strike + .22*ring*math.Exp(-6*time))
	})
}

func score() *render.Sound {
	track := make(mix, rate*duration*2)
	random := rand.New(rand.NewPCG(727, 142))
	chords := [][]int{
		{26, 45, 52, 53, 60}, {22, 41, 50, 53, 57}, {29, 48, 52, 57, 60},
		{24, 43, 50, 55, 60}, {26, 45, 53, 60, 64}, {22, 41, 53, 57, 62},
		{24, 43, 50, 52, 55}, {26, 45, 50, 57, 64}, {22, 41, 48, 53, 62},
		{29, 48, 53, 57, 64}, {24, 43, 50, 55, 62}, {22, 41, 50, 57, 65},
		{24, 43, 50, 55, 64}, {26, 45, 52, 57, 62},
	}
	for bar, chord := range chords {
		at := float64(bar * 2)
		length := 3.6
		if bar == len(chords)-1 {
			length = 4
		}
		for voice, note := range chord {
			for _, pan := range []float64{-.65, .65} {
				frequency := cycle * pitch(note) * (1 + .0026*pan)
				phase := random.Float64() * cycle
				level := .036
				if voice == 0 {
					level = .105
					phase = 0
				}
				track.event(at-.28, length, pan, func(time float64) float64 {
					env := window(time, 0, length, .98) * level
					angle := frequency*time + phase + .033*math.Sin(31*time+phase)
					swell := .65 + .35*math.Sin(2.3*time)
					return env * (math.Sin(angle) + swell*(.31*math.Sin(2*angle)+.21*math.Sin(3*angle)+.12*math.Sin(4*angle)))
				})
			}
		}
		if bar >= 3 && bar < 12 {
			for index, voice := range []int{1, 2, 1, 3, 1, 4, 2, 3} {
				if bar < 5 && index%2 == 1 {
					continue
				}
				volume := .048
				if index%4 == 0 {
					volume = .085
				}
				track.chime(at+float64(index)*.25, chord[voice], .42*math.Sin(float64(index)), volume)
			}
		}
	}
	for index, at := range []float64{.36, 2, 4, 5.5, 7, 9, 11, 12.5, 13.5, 15, 16, 17, 18, 18.5, 19, 21, 22, 23.5, 26} {
		strength := .58
		if index%2 == 0 {
			strength = .82
		}
		if at == 4 || at == 11 || at == 19 || at == 26 {
			strength = 1.15
		}
		track.hit(at, strength)
	}
	for index, at := range []float64{.64, 1.5, 4.04, 5.4, 8.43, 11, 12.5, 13.5, 15.45, 19, 21.3, 22.5, 24, 26.1, 27.2, 27.72} {
		note := []int{69, 76, 72, 69, 74, 69, 67, 64, 69, 72, 67, 65, 67, 62, 69, 76}[index]
		track.chime(at, note, .32*math.Sin(at*3), .091)
	}
	for _, at := range []float64{.4, 4, 7, 11, 12.5, 13.5, 15, 19, 21.25, 23.5, 26} {
		length := .94
		if at == 26 || at == 4 {
			length = 1.85
		}
		for _, pan := range []float64{-.83, .83} {
			low, high := 0., 0.
			track.event(at-length, 2*length, pan, func(time float64) float64 {
				distance := time - length + .076*pan
				filter := math.Exp(-math.Abs(distance) * 5)
				noise := random.Float64()*2 - 1
				high += (noise - high) * (.025 + .29*filter)
				low += (high - low) * .012
				return (high - low) * .175 * filter * window(time, 0, 2*length, .18)
			})
		}
	}
	for index := range 18 {
		phase := float64(index) / 18
		at := 23.45 + 2.3*(1-math.Pow(1-phase, 1.44))
		track.hit(at, .09+.21*phase)
	}
	for _, delay := range []int{15811, 21563, 28631, 40109} {
		for index := delay * 2; index < len(track); index++ {
			track[index] += .115 * track[(index-delay*2)^1]
		}
	}
	samples := make([]float32, len(track))
	for index, value := range track {
		fade := window(float64(index/2)/rate, 0, duration, .85)
		time := float64(index/2) / rate
		motion := .69 + .31*ease(time, 0, 4) + .09*window(time, 10, 23, 1.9) - .56*window(time, 24.98, 26.09, .32) - .24*ease(time, 27.4, 30)
		samples[index] = float32(.91 * fade * math.Tanh(1.55*value*motion))
	}
	return render.SoundOf(rate, 2, samples)
}
