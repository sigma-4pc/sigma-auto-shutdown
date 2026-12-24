package render

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

//go:embed assets/*.png
var assetsFS embed.FS

// Image is a decoded, straight-alpha RGBA image.
type Image struct {
	W, H int
	Pix  []byte // RGBA, row major, stride = W*4
}

var assetNames = []string{
	"gold_normal_146x41.png", "gold_over_146x41.png", "gold_down_146x41.png",
	"gold_normal_141x41.png", "gold_over_141x41.png", "gold_down_141x41.png",
	"red_normal_148x39.png", "red_over_148x39.png", "red_down_148x39.png",
	"power_normal_58x28.png", "power_over_58x28.png", "power_down_58x28.png",
	"logo_75x66.png", "social_facebook_45x45.png", "social_web_44x44.png",
}

var assets = map[string]*Image{}

// Load decodes every embedded image. It returns an error instead of
// panicking so the caller can surface a clear failure to the user.
func Load() error {
	for _, name := range assetNames {
		data, err := assetsFS.ReadFile("assets/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		src, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
		b := src.Bounds()
		nr := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(nr, nr.Bounds(), src, b.Min, draw.Src)
		img := &Image{W: b.Dx(), H: b.Dy(), Pix: make([]byte, len(nr.Pix))}
		copy(img.Pix, nr.Pix)
		assets[name] = img
	}
	for _, b := range Buttons {
		if b.Kind == KindIcon {
			if assets[b.Asset] == nil {
				return fmt.Errorf("missing image %q for button %q", b.Asset, b.Tip)
			}
			continue
		}
		for _, n := range assetFor(b, 0, 1, 2) {
			if assets[n] == nil {
				return fmt.Errorf("missing image %q", n)
			}
		}
	}
	return nil
}

func assetNamesFor(b Button) [3]string {
	switch b.Kind {
	case KindRed:
		return [3]string{"red_normal_148x39.png", "red_over_148x39.png", "red_down_148x39.png"}
	case KindPower:
		return [3]string{"power_normal_58x28.png", "power_over_58x28.png", "power_down_58x28.png"}
	default:
		if b.W == 141 {
			return [3]string{"gold_normal_141x41.png", "gold_over_141x41.png", "gold_down_141x41.png"}
		}
		return [3]string{"gold_normal_146x41.png", "gold_over_146x41.png", "gold_down_146x41.png"}
	}
}

func assetFor(b Button, states ...int) []string {
	names := assetNamesFor(b)
	out := make([]string, 0, len(states))
	for _, s := range states {
		out = append(out, names[s])
	}
	return out
}

// AssetName returns the image name used for a button in a given state
// (0 normal, 1 hover, 2 pressed).
func AssetName(b Button, state int) string {
	if b.Kind == KindIcon {
		return b.Asset
	}
	return assetNamesFor(b)[state]
}

// blend composites src over dst (both BGRA, dst is opaque) with straight
// alpha. It returns an error when the rectangles do not fit.
func blend(dst []byte, stride, dw, dh int, src *Image, dx, dy int) error {
	if dx < 0 || dy < 0 || dx+src.W > dw || dy+src.H > dh {
		return fmt.Errorf("image %dx%d at %d,%d does not fit in %dx%d", src.W, src.H, dx, dy, dw, dh)
	}
	for y := 0; y < src.H; y++ {
		so := y * src.W * 4
		do := (dy+y)*stride + dx*4
		for x := 0; x < src.W; x++ {
			a := uint32(src.Pix[so+3])
			switch a {
			case 0:
				// nothing to draw
			case 255:
				dst[do+0] = src.Pix[so+2]
				dst[do+1] = src.Pix[so+1]
				dst[do+2] = src.Pix[so+0]
			default:
				ia := 255 - a
				dst[do+0] = uint8((uint32(src.Pix[so+2])*a + uint32(dst[do+0])*ia + 127) / 255)
				dst[do+1] = uint8((uint32(src.Pix[so+1])*a + uint32(dst[do+1])*ia + 127) / 255)
				dst[do+2] = uint8((uint32(src.Pix[so+0])*a + uint32(dst[do+2])*ia + 127) / 255)
			}
			dst[do+3] = 255
			so += 4
			do += 4
		}
	}
	return nil
}

// Frame renders the whole window background and every image into dst,
// which must be a BGRA buffer of stride >= Width*4 holding at least
// Height rows. Text is drawn on top by the platform layer.
// hover and press are button indexes or -1.
func Frame(dst []byte, stride, w, h int, hover, press int) error {
	if len(dst) < stride*h {
		return fmt.Errorf("frame buffer too small: %d < %d", len(dst), stride*h)
	}
	// vertical gradient
	for y := 0; y < h; y++ {
		t := 0.0
		if h > 1 {
			t = float64(y) / float64(h-1)
		}
		r := uint8(float64(BgTop[0]) + float64(int(BgBottom[0])-int(BgTop[0]))*t + 0.5)
		g := uint8(float64(BgTop[1]) + float64(int(BgBottom[1])-int(BgTop[1]))*t + 0.5)
		b := uint8(float64(BgTop[2]) + float64(int(BgBottom[2])-int(BgTop[2]))*t + 0.5)
		row := dst[y*stride:]
		for x := 0; x < w; x++ {
			row[x*4+0] = b
			row[x*4+1] = g
			row[x*4+2] = r
			row[x*4+3] = 255
		}
	}
	logo := assets["logo_75x66.png"]
	if logo == nil {
		return fmt.Errorf("logo image not loaded")
	}
	if err := blend(dst, stride, w, h, logo, LogoX, LogoY); err != nil {
		return err
	}
	for i := range Buttons {
		b := Buttons[i]
		state := 0
		if press == i {
			state = 2
		} else if hover == i {
			state = 1
		}
		name := AssetName(b, state)
		img := assets[name]
		if img == nil {
			return fmt.Errorf("image %q not loaded", name)
		}
		dy := b.Y
		if b.Kind == KindIcon && press == i {
			dy++
		}
		if err := blend(dst, stride, w, h, img, b.X, dy); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
