package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os/exec"
	"testing"
)

func TestOptimizePNG(t *testing.T) {
	if _, err := exec.LookPath("pngquant"); err != nil {
		t.Skip("pngquant not installed")
	}

	tests := []struct {
		name          string
		width, height int
		wantW, wantH  int
	}{
		{"wide image is scaled to max width", 3000, 1999, 1200, 800},
		{"narrow tall image is unchanged", 900, 1600, 900, 1600},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := image.NewNRGBA(image.Rect(0, 0, tt.width, tt.height))
			for y := range tt.height {
				for x := range tt.width {
					img.Set(x, y, color.NRGBA{uint8(x), uint8(y), uint8(x + y), 255})
				}
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, img); err != nil {
				t.Fatal(err)
			}

			out, err := optimizePNG(buf.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := png.DecodeConfig(bytes.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Width != tt.wantW || cfg.Height != tt.wantH {
				t.Errorf("got %dx%d, want %dx%d", cfg.Width, cfg.Height, tt.wantW, tt.wantH)
			}
		})
	}
}
