package web

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

// Audit (2026-12-04): a coalition cover came as a 933×533 JPEG of ~500 KB shown as a thin strip; served again at a
// lower quality it weighs a fraction, same size and colours.
func TestShrinkJPEGWeighsLessAndStillDecodes(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 933, 533))
	for y := 0; y < 533; y++ {
		for x := 0; x < 933; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 7 % 256), uint8(y * 13 % 256), uint8((x ^ y) % 256), 255})
		}
	}
	var big bytes.Buffer
	if err := jpeg.Encode(&big, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	small := shrinkJPEG(big.Bytes())
	if len(small) >= big.Len()/2 {
		t.Fatalf("%d bytes from %d", len(small), big.Len())
	}
	got, err := jpeg.Decode(bytes.NewReader(small))
	if err != nil || got.Bounds() != img.Bounds() {
		t.Fatalf("decoded %v, %v", got, err)
	}
	if b := []byte("not an image"); !bytes.Equal(shrinkJPEG(b), b) {
		t.Fatal("what doesn't decode is served as it came")
	}
}
