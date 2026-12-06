package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
)

const (
	outW = 1280
	outH = 720
)

type converter struct {
	buf []byte
	xs  []int
}

func newConverter() *converter {
	return &converter{buf: make([]byte, outW*outH*3), xs: make([]int, outW)}
}

func (c *converter) fromJPEG(data []byte) ([]byte, error) {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	c.draw(img)
	return c.buf, nil
}

func (c *converter) fromImage(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	c.draw(img)
	out := make([]byte, len(c.buf))
	copy(out, c.buf)
	return out, nil
}

func (c *converter) draw(img image.Image) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return
	}
	scale := min(float64(outW)/float64(w), float64(outH)/float64(h))
	dw, dh := max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale))
	ox, oy := (outW-dw)/2, (outH-dh)/2
	if dw != outW || dh != outH {
		clear(c.buf)
	}
	for x := 0; x < dw; x++ {
		c.xs[x] = b.Min.X + x*w/dw
	}
	ycc, isYCC := img.(*image.YCbCr)
	for y := 0; y < dh; y++ {
		sy := b.Min.Y + y*h/dh
		row := c.buf[((oy+y)*outW+ox)*3:]
		for x := 0; x < dw; x++ {
			sx := c.xs[x]
			var r, g, bl uint8
			if isYCC {
				yi, ci := ycc.YOffset(sx, sy), ycc.COffset(sx, sy)
				r, g, bl = color.YCbCrToRGB(ycc.Y[yi], ycc.Cb[ci], ycc.Cr[ci])
			} else {
				cr, cg, cb, _ := img.At(sx, sy).RGBA()
				r, g, bl = uint8(cr>>8), uint8(cg>>8), uint8(cb>>8)
			}
			p := row[x*3 : x*3+3]
			p[0], p[1], p[2] = bl, g, r
		}
	}
}
