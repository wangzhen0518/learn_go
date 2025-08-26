package main

import (
	"image"
	"image/color"
	"image/gif"
	"io"
	"math"
	"math/rand"
	"os"
)

var palette = []color.Color{color.Black, color.White, color.RGBA{0x00, 0xff, 0x00, 0xff}}

const (
	whiteIndex = 0
	blackIndex = 1
	greenIndex = 2
)

func lissajous(out io.Writer, randGen *rand.Rand) {
	const (
		cycles    = 5
		res       = 0.001
		size      = 100
		nframes   = 64
		delay     = 8
		phaseStep = 2 * math.Pi / nframes
	)

	freq := randGen.Float64() * 3.0
	anim := gif.GIF{LoopCount: nframes}
	phase := 0.0
	// phaseStep := 2 * math.Pi / nframes
	for range nframes {
		rect := image.Rect(0, 0, 2*size+1, 2*size+1)
		img := image.NewPaletted(rect, palette)
		for t := 0.0; t < cycles*2*math.Pi; t += res {
			x := math.Sin(t)
			y := math.Sin(t*freq + phase)
			img.SetColorIndex(size+int(x*size+0.5), size+int(y*size+0.5), greenIndex)
		}
		phase += phaseStep
		anim.Delay = append(anim.Delay, delay)
		anim.Image = append(anim.Image, img)
	}
	gif.EncodeAll(out, &anim)
}

func main() {
	gen := rand.New(rand.NewSource(0))
	lissajous(os.Stdout, gen)
}
