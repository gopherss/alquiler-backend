package listings

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	"github.com/gen2brain/vpx/webp"
	"golang.org/x/image/draw"
)

const (
	maxImageDimension = 1600
	webpQuality       = 80
)

func convertToWebP(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decodificar imagen: %w", err)
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("dimensiones inválidas")
	}
	if w > maxImageDimension || h > maxImageDimension {
		scale := float64(maxImageDimension) / float64(max(w, h))
		nw := int(float64(w) * scale)
		nh := int(float64(h) * scale)
		resized := image.NewRGBA(image.Rect(0, 0, nw, nh))
		draw.CatmullRom.Scale(resized, resized.Bounds(), img, bounds, draw.Over, nil)
		img = resized
	}
	var out bytes.Buffer
	if err := webp.Encode(&out, img, webp.EncodeOptions{Quality: webpQuality, Method: 4}); err != nil {
		return nil, fmt.Errorf("codificar webp: %w", err)
	}
	return out.Bytes(), nil
}
