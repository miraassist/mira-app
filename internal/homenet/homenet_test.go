package homenet

import (
	"context"
	"errors"
	"net"
	"testing"
)

func TestHost(t *testing.T) {
	lookup := func(_ context.Context, host string) ([]net.IPAddr, error) {
		switch host {
		case "public.example":
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}}, nil
		case "inside.example":
			return []net.IPAddr{{IP: net.ParseIP("93.184.216.34")}, {IP: net.ParseIP("192.168.1.50")}}, nil
		}
		return nil, errors.New("no such host")
	}
	for host, want := range map[string]bool{
		"192.168.1.50": true, "10.0.0.1": true, "127.0.0.1": true, "169.254.1.1": true, "100.64.0.1": true, "0.0.0.0": true,
		"::1": true, "fe80::1%eth0": true, "fd00::1": true, "::ffff:192.168.1.50": true,
		"8.8.8.8": false, "2001:4860:4860::8888": false,
		"mealie": true, "nas.local": true, "NAS.Local.": true, "fritz.box": true, "nas.fritz.box": true, "x.home.arpa": true,
		"public.example": false, "inside.example": true, "nowhere.example": true, "3232235826": true,
	} {
		if got, _ := Host(context.Background(), lookup, host); got != want {
			t.Errorf("%s: %v, want %v", host, got, want)
		}
	}
	if _, err := Host(context.Background(), lookup, "nowhere.example"); err == nil {
		t.Error("the failed lookup is not reported")
	}
}
