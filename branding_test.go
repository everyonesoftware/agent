package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestDefaultFoxArtwork(t *testing.T) {
	svg, err := pwaAssets.ReadFile("pwa/icons/agent.svg")
	if err != nil {
		t.Fatal(err)
	}
	fox, err := pwaAssets.ReadFile("pwa/icons/daemon-fox.svg")
	if err != nil || !bytes.Equal(svg, fox) {
		t.Fatalf("compatibility favicon must contain the default fox: %v", err)
	}
	for _, geometry := range []string{`viewBox="0 0 128 128"`, `rx="19"`, `fill="#513439"`, `fill="#e87956"`, `fill="#f8d7b2"`} {
		if !strings.Contains(string(svg), geometry) {
			t.Errorf("approved Red fox geometry missing %s", geometry)
		}
	}
	for _, path := range []string{"apps/android/app/src/main/res/drawable-nodpi/agent_icon.png", "apps/windows/Daemon.App/Assets/Daemon.png"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		size := img.Bounds().Dx()
		// Check the fox face, the burgundy tile and its charcoal surround.
		for _, pixel := range []struct {
			x, y int
			rgb  [3]uint32
		}{
			{size / 2, size / 2, [3]uint32{0xe8, 0x79, 0x56}},
			{size / 2, size / 10, [3]uint32{0x51, 0x34, 0x39}},
			{0, 0, [3]uint32{0x1b, 0x17, 0x18}},
		} {
			r, g, b, _ := img.At(pixel.x, pixel.y).RGBA()
			if got := [3]uint32{r >> 8, g >> 8, b >> 8}; got != pixel.rgb {
				t.Errorf("%s pixel (%d,%d) = %v, want %v", path, pixel.x, pixel.y, got, pixel.rgb)
			}
		}
	}
}
