// Build in reference/x-image to select the pinned upstream decoders.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func write(data []byte) {
	if n, err := os.Stdout.Write(data); err != nil || n != len(data) {
		panic("image output")
	}
}

func pixel(b []byte, r, g, blue, a uint32) {
	binary.BigEndian.PutUint16(b, uint16(r))
	binary.BigEndian.PutUint16(b[2:], uint16(g))
	binary.BigEndian.PutUint16(b[4:], uint16(blue))
	binary.BigEndian.PutUint16(b[6:], uint16(a))
}

func model(m color.Model) {
	if p, ok := m.(color.Palette); ok {
		report("palette", len(p))
		var b [8]byte
		for _, c := range p {
			r, g, blue, a := c.RGBA()
			pixel(b[:], r, g, blue, a)
			write(b[:])
		}
		return
	}
	for i, c := range [...]color.Model{color.RGBAModel, color.RGBA64Model, color.NRGBAModel, color.NRGBA64Model, color.GrayModel, color.Gray16Model, color.YCbCrModel, color.NYCbCrAModel, color.CMYKModel, color.AlphaModel, color.Alpha16Model} {
		if m == c {
			report("model", i)
			return
		}
	}
	panic("unrecognized color model")
}

func inspect(data []byte) {
	r := bytes.NewReader(data)
	cfg, format, err := image.DecodeConfig(r)
	if err != nil {
		panic("config")
	}
	report(format, cfg.Width, cfg.Height)
	model(cfg.ColorModel)
	r.Reset(data)
	img, name, err2 := image.Decode(r)
	if err2 != nil {
		panic("pixels")
	}
	bounds := img.Bounds()
	report(name, bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Max.Y)
	model(img.ColorModel())
	row := make([]byte, bounds.Dx()*8)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			red, green, blue, alpha := img.At(x, y).RGBA()
			pixel(row[(x-bounds.Min.X)*8:], red, green, blue, alpha)
		}
		write(row)
	}
}

func main() {
	files := os.Args[1:]
	reject := len(files) > 0 && files[0] == "-reject"
	if reject {
		files = files[1:]
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			panic("input")
		}
		if reject {
			if _, _, err := image.Decode(bytes.NewReader(data)); err == nil {
				panic("accepted invalid file")
			}
			continue
		}
		inspect(data)
	}
}
func report(v ...any) {
	if _, err := fmt.Println(v...); err != nil {
		panic(err)
	}
}
