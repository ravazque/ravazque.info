package web

import (
	"bytes"
	"image/jpeg"
)

// shrinkJPEG serves a coalition cover again at quality 72, same size, when that weighs less (the CDN's are ~500 KB for a
// strip on the page); anything that doesn't decode goes out as it came.
// shortcut: no downscale (the covers are under 1000 px wide), add one if the CDN starts sending bigger ones.
func shrinkJPEG(b []byte) []byte {
	img, err := jpeg.Decode(bytes.NewReader(b))
	if err != nil {
		return b
	}
	var out bytes.Buffer
	if jpeg.Encode(&out, img, &jpeg.Options{Quality: 72}) != nil || out.Len() >= len(b) {
		return b
	}
	return out.Bytes()
}
