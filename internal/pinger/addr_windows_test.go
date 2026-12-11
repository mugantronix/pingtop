//go:build windows

package pinger

import (
	"context"
	"testing"
	"time"
)

// TestResolveIPv4RoundTripsThroughPackedString pins the contract the
// UI's name-resolution display depends on: whatever resolveIPv4 packs,
// packedIPv4String turns back into the same dotted address.
func TestResolveIPv4RoundTripsThroughPackedString(t *testing.T) {
	for _, host := range []string{"127.0.0.1", "8.8.4.4", "10.20.30.40"} {
		packed, err := resolveIPv4(host)
		if err != nil {
			t.Fatalf("resolveIPv4(%q): %v", host, err)
		}
		if got := packedIPv4String(packed); got != host {
			t.Errorf("round trip of %q gave %q", host, got)
		}
	}
}

// TestPingerReportsItsResolvedAddress checks that a running pinger
// stamps the address it resolved onto its updates — from the very
// first one (the pre-send snapshot) — since the UI's "resolve on"
// mode shows that address in place of the entered name.
func TestPingerReportsItsResolvedAddress(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test; skipped in -short")
	}

	updates := make(chan StatsUpdate, 16)
	p := &Pinger{
		ID:       "localhost-test",
		Host:     "127.0.0.1",
		Interval: 200 * time.Millisecond,
		Size:     24,
		Updates:  updates,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- p.Run(ctx) }()

	select {
	case u := <-updates:
		cancel()
		<-done
		if u.Addr != "127.0.0.1" {
			t.Errorf("first update's Addr = %q, want %q", u.Addr, "127.0.0.1")
		}
	case <-time.After(2500 * time.Millisecond):
		cancel()
		<-done
		t.Fatal("no update within deadline")
	}
}
