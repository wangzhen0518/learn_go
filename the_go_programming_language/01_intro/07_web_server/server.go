package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"io"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

var mu sync.Mutex
var count int

var palette = []color.Color{color.Black, color.White, color.RGBA{0x00, 0xff, 0x00, 0xff}}

const (
	whiteIndex = 0
	blackIndex = 1
	greenIndex = 2
)

type LissajousConfig struct {
	cycles         uint
	size           int
	nframes        uint
	delay          int
	innerPhaseStep float64
}

func configToString(config LissajousConfig) string {
	return fmt.Sprintf("cycles_%d-size_%d-nframes_%d-delay_%d-step_%f",
		config.cycles, config.size, config.nframes, config.delay, config.innerPhaseStep)
}

func lissajous(randGen *rand.Rand, config LissajousConfig) gif.GIF {
	freq := randGen.Float64() * 3.0
	phase := randGen.Float64() * 2 * math.Pi
	phaseStep := 2 * math.Pi / float64(config.nframes)
	anim := gif.GIF{LoopCount: int(config.nframes)}
	// phaseStep := 2 * math.Pi / nframes
	for range config.nframes {
		rect := image.Rect(0, 0, 2*config.size+1, 2*config.size+1)
		img := image.NewPaletted(rect, palette)
		for t := 0.0; t < float64(config.cycles)*2*math.Pi; t += config.innerPhaseStep {
			x := math.Sin(t)
			y := math.Sin(t*freq + phase)
			img.SetColorIndex(config.size+int(x*float64(config.size)+0.5), config.size+int(y*float64(config.size)+0.5), greenIndex)
		}
		phase += phaseStep
		anim.Delay = append(anim.Delay, config.delay)
		anim.Image = append(anim.Image, img)
	}
	return anim
}

func showRequestInfo(w io.Writer, r *http.Request) {
	fmt.Fprintf(w, "%s Count %4d %s\n", strings.Repeat("=", 34), count, strings.Repeat("=", 34))

	fmt.Fprintf(w, "%s %s %s\n", r.Method, r.URL, r.Proto)
	for k, v := range r.Header {
		fmt.Fprintf(w, "Header[%q] = %q\n", k, v)
	}
	fmt.Fprintf(w, "Host = %q\n", r.Host)
	fmt.Fprintf(w, "RemoteAddr = %q\n", r.RemoteAddr)

	if err := r.ParseForm(); err != nil {
		log.Print(err)
	}
	for k, v := range r.Form {
		fmt.Fprintf(w, "Form[%q] = %q\n", k, v)
	}

	fmt.Fprintln(w, strings.Repeat("=", 80))
}

func handler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	count++
	mu.Unlock()

	showRequestInfo(w, r)
}

func counter(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	fmt.Fprintf(w, "Count %d\n", count)
	mu.Unlock()

	showRequestInfo(w, r)
}

func parseToInt(s string) int {
	x, err := strconv.Atoi(s)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse %q to int: %v\n", s, err)
		os.Exit(1)
	}
	return x
}

func main() {
	randGen := rand.New(rand.NewSource(0))
	handler := func(w http.ResponseWriter, r *http.Request) {
		showRequestInfo(os.Stdout, r)

		config := LissajousConfig{
			5,
			100,
			64,
			8,
			0.001,
		}

		if err := r.ParseForm(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to parse form:%v\n", err)
			os.Exit(1)
		}
		for k, v := range r.Form {
			switch k {
			case "cycles":
				config.cycles = uint(parseToInt(v[0]))
			case "size":
				config.size = parseToInt(v[0])
			case "nframes":
				config.nframes = uint(parseToInt(v[0]))
			case "delay":
				config.delay = parseToInt(v[0])
			case "step":
				step, err := strconv.ParseFloat(v[0], 64)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Failed to parse %q to float64: %v\n", v[0], err)
					os.Exit(1)
				}
				config.innerPhaseStep = step
			default:
				fmt.Fprintf(os.Stderr, "Unknown parameter: %v\n", k)

			}
		}

		genGif := lissajous(randGen, config)

		filename := fmt.Sprintf("figures/%s.gif", configToString(config))
		fp, err := os.Create(filename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create file %q: %v\n", filename, err)
			os.Exit(1)
		}
		gif.EncodeAll(fp, &genGif)
		fp.Close()

		gif.EncodeAll(w, &genGif)
	}

	fmt.Println("Serve at http://localhost:8000")

	http.HandleFunc("/", handler)
	http.HandleFunc("/count", counter)

	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}
