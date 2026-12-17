package drawing

import (
	"bytes"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

// decodeRaster returns tightly packed 8-bit RGB, top row first.
// Images larger than about 8 megapixels are subsampled.
func decodeRaster(data []byte) ([]byte, int, int, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0, err
	}
	step := 1
	for (w/step)*(h/step) > 8_000_000 {
		step++
	}
	ow, oh := w/step, h/step
	rgb := make([]byte, ow*oh*3)
	i := 0
	for y := 0; y < oh; y++ {
		for x := 0; x < ow; x++ {
			r, g, bl, a := img.At(b.Min.X+x*step, b.Min.Y+y*step).RGBA()
			if a == 0 {
				rgb[i], rgb[i+1], rgb[i+2] = 255, 255, 255
			} else {
				rgb[i] = uint8((r * 255) / a)
				rgb[i+1] = uint8((g * 255) / a)
				rgb[i+2] = uint8((bl * 255) / a)
			}
			i += 3
		}
	}
	return rgb, ow, oh, nil
}
