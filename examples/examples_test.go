package examples

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const minBytes = 300

var (
	sites       = []string{"papermod", "blowfish", "coder", "stack", "congo"}
	maskedSizes = map[int]bool{16: true, 32: true}
)

func TestExampleSites(t *testing.T) {
	for _, site := range sites {
		t.Run(site, func(t *testing.T) {
			out := buildSite(t, site)
			icons, _ := filepath.Glob(filepath.Join(out, "images", "*.png"))
			if len(icons) == 0 {
				t.Fatalf("no icons generated in %s", out)
			}
			for _, icon := range icons {
				checkIcon(t, icon)
			}
			checkManifest(t, out)
		})
	}
}

func buildSite(t *testing.T, site string) string {
	t.Helper()
	if err := os.RemoveAll(filepath.Join(site, "resources")); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	cmd := exec.Command("hugo", "--minify", "-d", out)
	cmd.Dir = site
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hugo build failed: %v\n%s", err, output)
	}
	return out
}

func checkIcon(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() < minBytes {
		t.Errorf("%s: %d bytes, want at least %d", path, info.Size(), minBytes)
	}

	img := decodePNG(t, path)
	bounds := img.Bounds()
	corner := pixel(img, bounds.Min.X, bounds.Min.Y)
	center := pixel(img, bounds.Dx()/2, bounds.Dy()/2)

	if corner == center {
		t.Errorf("%s: flat image, corner and center are both %v", path, corner)
	}
	if maskedSizes[bounds.Dx()] && corner.A != 0 {
		t.Errorf("%s: %dpx icon not masked, corner alpha %d", path, bounds.Dx(), corner.A)
	}
}

type manifest struct {
	Icons []struct {
		Src   string `json:"src"`
		Sizes string `json:"sizes"`
	} `json:"icons"`
}

func checkManifest(t *testing.T, out string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(out, "favicons.webmanifest"))
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("invalid manifest: %v", err)
	}
	want := map[string]bool{"192x192": false, "512x512": false}
	for _, icon := range m.Icons {
		want[icon.Sizes] = true
		img := decodePNG(t, filepath.Join(out, filepath.FromSlash(icon.Src)))
		if got := fmt.Sprintf("%dx%d", img.Bounds().Dx(), img.Bounds().Dy()); got != icon.Sizes {
			t.Errorf("manifest icon %s is %s, want %s", icon.Src, got, icon.Sizes)
		}
	}
	for size, found := range want {
		if !found {
			t.Errorf("manifest missing %s icon", size)
		}
	}
}

func decodePNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return img
}

func pixel(img image.Image, x, y int) color.NRGBA {
	return color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
}
