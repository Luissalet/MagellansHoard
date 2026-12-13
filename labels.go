package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strconv"
)

// Draw labels in the response only. Keep the archived screenshot unmodified.
var digits = [10]string{"111101101101111", "010110010010111", "111001111100111", "111001111001111", "101101111001001", "111100111001111", "111100111101111", "111001001001001", "111101111101111", "111101111001111"}

func annotate(m M) error {
	data, _ := m["image"].(string)
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	shot, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	canvas := image.NewRGBA(shot.Bounds())
	draw.Draw(canvas, canvas.Bounds(), shot, image.Point{}, draw.Src)
	fill := func(box image.Rectangle, ink color.Color) {
		draw.Draw(canvas, box, image.NewUniform(ink), image.Point{}, draw.Src)
	}
	controls, _ := m["items"].([]any)
	for i, o := range controls {
		item, ok := o.(map[string]any)
		if !ok || item["visible"] != true {
			continue
		}
		box, _ := item["box"].([]any)
		if len(box) != 4 {
			continue
		}
		n := func(k int) int { v, _ := box[k].(float64); return int(v) }
		rect := image.Rect(n(0), n(1), n(0)+n(2), n(1)+n(3)).Intersect(canvas.Bounds())
		if rect.Empty() {
			continue
		}
		label := strconv.Itoa(i + 1)
		item["label"] = i + 1
		width := len(label)*8 + 6
		x, y := min(rect.Min.X, canvas.Bounds().Dx()-width), max(0, rect.Min.Y-15)
		fill(image.Rect(x, y, x+width, y+16), color.RGBA{7, 55, 50, 255})
		fill(image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+2), color.RGBA{0, 180, 158, 255})
		for j, d := range label {
			for k, v := range digits[d-'0'] {
				if v == '1' {
					u, v := x+4+j*8+k%3*2, y+3+k/3*2
					fill(image.Rect(u, v, u+2, v+2), color.White)
				}
			}
		}
	}
	var b bytes.Buffer
	if jpeg.Encode(&b, canvas, &jpeg.Options{Quality: 90}) != nil {
		return fmt.Errorf("cannot label screenshot")
	}
	m["original_image_sha256"] = m["image_sha256"]
	m["image"] = base64.StdEncoding.EncodeToString(b.Bytes())
	m["image_sha256"] = digest(b.String())
	return nil
}
