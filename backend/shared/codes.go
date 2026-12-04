package shared

import "crypto/rand"

// 32 symbols without look-alikes (no 0/O, 1/I); 256 % 32 == 0 so there is no modulo bias.
const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func randomCode(length int) string {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	for i, b := range buf {
		buf[i] = codeAlphabet[int(b)%len(codeAlphabet)]
	}
	return string(buf)
}

func NewBookingReference() string { return "BK-" + randomCode(8) }

func NewTicketNumber() string { return "TKT-" + randomCode(8) }

// NewTicketCode returns the 100-bit secret encoded in a ticket's QR code.
func NewTicketCode() string { return randomCode(20) }
