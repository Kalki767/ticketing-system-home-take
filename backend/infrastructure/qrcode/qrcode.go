package qrcode

import qr "github.com/skip2/go-qrcode"

const imageSize = 320

type Renderer struct{}

func (Renderer) PNG(content string) ([]byte, error) {
	return qr.Encode(content, qr.Medium, imageSize)
}
