package imageutil

import (
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// A4 at these resolutions exercises the normal and large-scan paths.
var benchmarkSizes = []struct {
	name string
	w, h int
}{
	{"300dpi", 2480, 3508},
	{"600dpi", 4960, 7016},
}

func syntheticRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	left, right := w/10, w*9/10
	top, bottom := h/10, h*9/10
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(30 + (x*17+y*7)%80),
				G: uint8(40 + (x*11+y*13)%70),
				B: uint8(50 + (x*5+y*19)%60),
				A: 255,
			})
		}
	}
	return img
}

func syntheticGray(w, h int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetGray(x, y, color.Gray{Y: 255})
		}
	}
	left, right := w/10, w*9/10
	top, bottom := h/10, h*9/10
	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			img.SetGray(x, y, color.Gray{Y: uint8(40 + (x*13+y*17)%80)})
		}
	}
	return img
}

func writeBenchmarkImage(b *testing.B, img image.Image, name string, encode func(*os.File, image.Image) error) string {
	b.Helper()
	path := filepath.Join(b.TempDir(), name)
	file, err := os.Create(path)
	if err != nil {
		b.Fatal(err)
	}
	if err := encode(file, img); err != nil {
		file.Close()
		b.Fatal(err)
	}
	if err := file.Close(); err != nil {
		b.Fatal(err)
	}
	return path
}

func BenchmarkTrimBounds(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(size.name+"/rgba", func(b *testing.B) {
			img := syntheticRGBA(size.w, size.h)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, ok := trimBounds(img, 242)
				if !ok {
					b.Fatal("unexpected blank image")
				}
			}
		})
		b.Run(size.name+"/gray", func(b *testing.B) {
			img := syntheticGray(size.w, size.h)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, ok := trimBounds(img, 242)
				if !ok {
					b.Fatal("unexpected blank image")
				}
			}
		})
	}
}

func BenchmarkEncodeMode(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(size.name+"/rgba/default", func(b *testing.B) {
			img := croppedImage{Image: syntheticRGBA(size.w, size.h), rect: image.Rect(0, 0, size.w, size.h)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := EncodeMode(img, "default"); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(size.name+"/gray/default", func(b *testing.B) {
			img := croppedImage{Image: syntheticGray(size.w, size.h), rect: image.Rect(0, 0, size.w, size.h)}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := EncodeMode(img, "default"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	b.Run("300dpi/rgba/optimised", func(b *testing.B) {
		img := croppedImage{Image: syntheticRGBA(2480, 3508), rect: image.Rect(0, 0, 2480, 3508)}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := EncodeMode(img, "optimised"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkLoadAndTrim(b *testing.B) {
	for _, size := range benchmarkSizes {
		b.Run(size.name+"/png", func(b *testing.B) {
			path := writeBenchmarkImage(b, syntheticRGBA(size.w, size.h), "page.png", func(f *os.File, img image.Image) error {
				return png.Encode(f, img)
			})
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := LoadAndTrim(path, 242); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(size.name+"/jpeg", func(b *testing.B) {
			path := writeBenchmarkImage(b, syntheticRGBA(size.w, size.h), "page.jpg", func(f *os.File, img image.Image) error {
				return jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
			})
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := LoadAndTrim(path, 242); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
