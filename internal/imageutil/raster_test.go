package imageutil

import (
	"image"
	"image/color"
	"testing"
)

func TestRasterMatchesCompositing(t *testing.T) {
	rect := image.Rect(0, 0, 3, 2)
	rgba := image.NewRGBA(rect)
	nrgba := image.NewNRGBA(rect)
	gray := image.NewGray(rect)
	ycbcr := image.NewYCbCr(rect, image.YCbCrSubsampleRatio444)

	for i, c := range []color.NRGBA{
		{R: 255, G: 0, B: 0, A: 255},
		{R: 0, G: 128, B: 255, A: 128},
		{R: 10, G: 20, B: 30, A: 0},
		{R: 200, G: 150, B: 100, A: 255},
		{R: 1, G: 2, B: 3, A: 64},
		{R: 250, G: 240, B: 230, A: 255},
	} {
		x, y := i%3, i/3
		nrgba.SetNRGBA(x, y, c)
		rgba.Set(x, y, c)
		gray.SetGray(x, y, color.Gray{Y: c.R})
		yy, cb, cr := color.RGBToYCbCr(c.R, c.G, c.B)
		ycbcr.Y[ycbcr.YOffset(x, y)] = yy
		ycbcr.Cb[ycbcr.COffset(x, y)] = cb
		ycbcr.Cr[ycbcr.COffset(x, y)] = cr
	}

	for _, tc := range []struct {
		name string
		img  image.Image
	}{
		{"rgba", rgba},
		{"nrgba", nrgba},
		{"gray", gray},
		{"ycbcr", ycbcr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := toRaster(tc.img)
			for y := 0; y < r.height; y++ {
				for x := 0; x < r.width; x++ {
					wantR, wantG, wantB := compositeRGB(tc.img.At(x, y))
					var gotR, gotG, gotB byte
					if r.channels == 1 {
						gotR, gotG, gotB = r.pix[y*r.stride+x], r.pix[y*r.stride+x], r.pix[y*r.stride+x]
					} else {
						i := y*r.stride + x*3
						gotR, gotG, gotB = r.pix[i], r.pix[i+1], r.pix[i+2]
					}
					if gotR != wantR || gotG != wantG || gotB != wantB {
						t.Fatalf("pixel %d,%d: got %d,%d,%d want %d,%d,%d", x, y, gotR, gotG, gotB, wantR, wantG, wantB)
					}
				}
			}
		})
	}
}

func TestRasterCroppedOffset(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 60, 70))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 255, 255, 255, 255
	}
	img.Set(17, 17, color.RGBA{R: 255, A: 255})
	cropped := croppedImage{Image: img, rect: image.Rect(10, 10, 50, 60)}
	r := toRaster(cropped)
	if r.width != 40 || r.height != 50 || r.channels != 3 {
		t.Fatalf("unexpected raster: %dx%d ch=%d", r.width, r.height, r.channels)
	}
	i := 7*r.stride + 7*3
	if got := [3]byte{r.pix[i], r.pix[i+1], r.pix[i+2]}; got != [3]byte{255, 0, 0} {
		t.Fatalf("cropped pixel = %v", got)
	}
}
