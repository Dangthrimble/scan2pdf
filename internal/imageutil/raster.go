package imageutil

import (
	"image"
	"image/color"
)

// raster is an 8-bit, row-major view of a cropped image. channels is 1 for
// greyscale or 3 for RGB; alpha has already been composited onto white.
type raster struct {
	pix      []byte
	width    int
	height   int
	stride   int
	channels int
}

func (r raster) bounds() image.Rectangle {
	return image.Rect(0, 0, r.width, r.height)
}

// toRaster converts an image to a concrete pixel buffer. It avoids At calls for
// the formats produced by the standard library's image decoders.
func toRaster(img image.Image) raster {
	switch typed := img.(type) {
	case croppedImage:
		return rasterFromRect(typed.Image, typed.rect)
	default:
		return rasterFromRect(img, img.Bounds())
	}
}

func rasterFromRect(img image.Image, rect image.Rectangle) raster {
	rect = rect.Intersect(img.Bounds())
	if rect.Empty() {
		return raster{}
	}
	w, h := rect.Dx(), rect.Dy()

	switch typed := img.(type) {
	case *image.Gray:
		pix := make([]byte, w*h)
		for y := 0; y < h; y++ {
			src := typed.Pix[(rect.Min.Y+y-typed.Rect.Min.Y)*typed.Stride+(rect.Min.X-typed.Rect.Min.X):]
			copy(pix[y*w:(y+1)*w], src[:w])
		}
		return raster{pix: pix, width: w, height: h, stride: w, channels: 1}
	case *image.NRGBA:
		pix := make([]byte, w*h*3)
		for y := 0; y < h; y++ {
			row := typed.Pix[(rect.Min.Y+y-typed.Rect.Min.Y)*typed.Stride+(rect.Min.X-typed.Rect.Min.X):]
			out := pix[y*w*3:]
			for x := 0; x < w; x++ {
				src := row[x*4:]
				a := uint32(src[3])
				out[x*3+0] = composite(src[0], a)
				out[x*3+1] = composite(src[1], a)
				out[x*3+2] = composite(src[2], a)
			}
		}
		return raster{pix: pix, width: w, height: h, stride: w * 3, channels: 3}
	case *image.RGBA:
		pix := make([]byte, w*h*3)
		for y := 0; y < h; y++ {
			row := typed.Pix[(rect.Min.Y+y-typed.Rect.Min.Y)*typed.Stride+(rect.Min.X-typed.Rect.Min.X):]
			out := pix[y*w*3:]
			for x := 0; x < w; x++ {
				src := row[x*4:]
				a := src[3]
				out[x*3+0] = compositePremultiplied(src[0], a)
				out[x*3+1] = compositePremultiplied(src[1], a)
				out[x*3+2] = compositePremultiplied(src[2], a)
			}
		}
		return raster{pix: pix, width: w, height: h, stride: w * 3, channels: 3}
	case *image.YCbCr:
		pix := make([]byte, w*h*3)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				r, g, b := color.YCbCrToRGB(
					typed.Y[typed.YOffset(rect.Min.X+x, rect.Min.Y+y)],
					typed.Cb[typed.COffset(rect.Min.X+x, rect.Min.Y+y)],
					typed.Cr[typed.COffset(rect.Min.X+x, rect.Min.Y+y)],
				)
				i := (y*w + x) * 3
				pix[i], pix[i+1], pix[i+2] = r, g, b
			}
		}
		return raster{pix: pix, width: w, height: h, stride: w * 3, channels: 3}
	default:
		pix := make([]byte, w*h*3)
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				n := color.NRGBAModel.Convert(img.At(rect.Min.X+x, rect.Min.Y+y)).(color.NRGBA)
				i := (y*w + x) * 3
				pix[i+0] = composite(n.R, uint32(n.A))
				pix[i+1] = composite(n.G, uint32(n.A))
				pix[i+2] = composite(n.B, uint32(n.A))
			}
		}
		return raster{pix: pix, width: w, height: h, stride: w * 3, channels: 3}
	}
}

func composite(value uint8, alpha uint32) uint8 {
	return uint8((uint32(value)*alpha + 255*(255-alpha)) / 255)
}

func trimBounds(img image.Image, threshold uint8) (image.Rectangle, bool) {
	return trimRaster(toRaster(img), threshold)
}

func trimRaster(r raster, threshold uint8) (image.Rectangle, bool) {
	if r.width == 0 || r.height == 0 {
		return image.Rectangle{}, false
	}
	minX, minY := r.width, r.height
	maxX, maxY := -1, -1
	for y := 0; y < r.height; y++ {
		row := r.pix[y*r.stride:]
		for x := 0; x < r.width; x++ {
			white := true
			if r.channels == 1 {
				white = row[x] >= threshold
			} else {
				i := x * 3
				white = row[i] >= threshold && row[i+1] >= threshold && row[i+2] >= threshold
			}
			if white {
				continue
			}
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if maxX < 0 {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// compositeRGB reports the white-composited 8-bit RGB value used by tests.
func compositeRGB(c color.Color) (uint8, uint8, uint8) {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	if n.A == 255 {
		return n.R, n.G, n.B
	}
	if n.A == 0 {
		return 255, 255, 255
	}
	return composite(n.R, uint32(n.A)), composite(n.G, uint32(n.A)), composite(n.B, uint32(n.A))
}

// compositePremultiplied matches color.NRGBAModel conversion followed by white
// compositing, without allocating an interface value per pixel.
func compositePremultiplied(c, a uint8) uint8 {
	if a == 255 {
		return c
	}
	if a == 0 {
		return 255
	}
	a16 := uint32(a) * 0x101
	r16 := uint32(c) * 0x101
	unpremultiplied := (r16 * 0xffff) / a16
	return composite(uint8(unpremultiplied>>8), uint32(a))
}
