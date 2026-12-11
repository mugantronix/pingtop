package pinger

import "testing"

// pack builds an address the way resolveIPv4 does: first octet in the
// lowest byte.
func pack(a, b, c, d byte) uint32 {
	return uint32(a) | uint32(b)<<8 | uint32(c)<<16 | uint32(d)<<24
}

func TestPackedIPv4String(t *testing.T) {
	for _, tc := range []struct {
		name string
		addr uint32
		want string
	}{
		{"loopback", pack(127, 0, 0, 1), "127.0.0.1"},
		{"asymmetric octets", pack(8, 8, 4, 4), "8.8.4.4"},
		{"distinct octets keep their order", pack(10, 20, 30, 40), "10.20.30.40"},
		{"all zero", 0, "0.0.0.0"},
		{"all ones", pack(255, 255, 255, 255), "255.255.255.255"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := packedIPv4String(tc.addr); got != tc.want {
				t.Errorf("packedIPv4String(%#x) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}
