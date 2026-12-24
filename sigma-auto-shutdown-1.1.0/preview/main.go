// Command preview renders the exact back-buffer the Windows build draws
// (background + all images, no text) and writes it as a PNG so the result
// can be inspected without a Windows machine.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"sigmaautoshutdown/render"
)

func main() {
	out := "frame.png"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	hover, press := -1, -1
	if len(os.Args) > 3 {
		fmt.Sscanf(os.Args[2], "%d", &hover)
		fmt.Sscanf(os.Args[3], "%d", &press)
	}
	if err := render.Load(); err != nil {
		fmt.Fprintln(os.Stderr, "load:", err)
		os.Exit(1)
	}
	w, h := render.Width, render.Height
	buf := make([]byte, w*h*4)
	if err := render.Frame(buf, w*4, w, h, hover, press); err != nil {
		fmt.Fprintln(os.Stderr, "frame:", err)
		os.Exit(1)
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4+0] = buf[i*4+2]
		img.Pix[i*4+1] = buf[i*4+1]
		img.Pix[i*4+2] = buf[i*4+0]
		img.Pix[i*4+3] = 255
	}
	f, err := os.Create(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "create:", err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, "encode:", err)
		os.Exit(1)
	}
	fmt.Println("wrote", out, w, "x", h)
}
