package utils

import (
	"context"
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

func TestParsePort(t *testing.T) {
	valid := map[string]int{"1": 1, "443": 443, "65535": 65535}
	for in, want := range valid {
		got, err := ParsePort(in)
		if err != nil || got != want {
			t.Errorf("ParsePort(%q) = %d, %v; want %d, nil", in, got, err, want)
		}
	}

	invalid := []string{"", "0", "65536", "-1", "+80", "http", "80a", " 80"}
	for _, in := range invalid {
		if got, err := ParsePort(in); err == nil {
			t.Errorf("ParsePort(%q) = %d, nil; want an error", in, got)
		}
	}
}

func TestClassifyDialError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want CheckStatus
	}{
		{"dns not found", &net.DNSError{Err: "no such host", Name: "nope.invalid", IsNotFound: true}, CheckDNSFail},
		{"dns timeout is still a dns failure", &net.DNSError{Err: "i/o timeout", Name: "slow.example", IsTimeout: true}, CheckDNSFail},
		{"refused", &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", errConnRefused)}, CheckRefused},
		{"timeout", &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}, CheckTimeout},
		{"anything else", errors.New("network is unreachable"), CheckFailed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyDialError(tt.err); got != tt.want {
				t.Errorf("classifyDialError() = %q, want %q", got, tt.want)
			}
		})
	}
}

// listenLocal opens a TCP listener on a free loopback port and returns it with its port.
func listenLocal(t *testing.T) (net.Listener, int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen on loopback: %v", err)
	}
	return ln, ln.Addr().(*net.TCPAddr).Port
}

func TestCheckTCP_Open(t *testing.T) {
	ln, port := listenLocal(t)
	defer ln.Close()

	result := CheckTCP("127.0.0.1", port, 5*time.Second)

	if result.Status != CheckOpen {
		t.Fatalf("Status = %q (error: %v), want %q", result.Status, result.Error, CheckOpen)
	}
	if result.Error != nil {
		t.Errorf("Error = %v, want nil", result.Error)
	}
	if result.RemoteIP != "127.0.0.1" {
		t.Errorf("RemoteIP = %q, want %q", result.RemoteIP, "127.0.0.1")
	}
	if result.Host != "127.0.0.1" || result.Port != port || result.Timeout != 5*time.Second {
		t.Errorf("Host/Port/Timeout = %q/%d/%v, want the inputs echoed back", result.Host, result.Port, result.Timeout)
	}
}

func TestCheckTCP_Refused(t *testing.T) {
	// Grab a free port, then close the listener so nothing is listening on it.
	ln, port := listenLocal(t)
	ln.Close()

	result := CheckTCP("127.0.0.1", port, 5*time.Second)

	if result.Status != CheckRefused {
		t.Fatalf("Status = %q (error: %v), want %q", result.Status, result.Error, CheckRefused)
	}
	if result.Error == nil {
		t.Errorf("Error = nil, want the dial error")
	}
	if result.RemoteIP != "127.0.0.1" {
		t.Errorf("RemoteIP = %q, want %q", result.RemoteIP, "127.0.0.1")
	}
}

func TestDialAny_ReturnsOpenAddressWithoutWaitingForDeadOnes(t *testing.T) {
	ln, port := listenLocal(t)
	defer ln.Close()

	// 192.0.2.0/24 is reserved for documentation (RFC 5737): nothing answers there.
	addrs := []net.IPAddr{
		{IP: net.ParseIP("192.0.2.1")},
		{IP: net.ParseIP("127.0.0.1")},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	addr, err := dialAny(ctx, addrs, port)

	if err != nil {
		t.Fatalf("dialAny() error = %v, want nil because 127.0.0.1 is listening", err)
	}
	if addr.String() != "127.0.0.1" {
		t.Errorf("dialAny() address = %q, want the one that accepted, %q", addr.String(), "127.0.0.1")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("dialAny() took %v; it should not wait for the address that never answers", elapsed)
	}
}

func TestDialAny_AllFailReportsFirstAddress(t *testing.T) {
	// Grab a free port, then close the listener so nothing is listening on it.
	ln, port := listenLocal(t)
	ln.Close()

	addrs := []net.IPAddr{
		{IP: net.ParseIP("127.0.0.1")},
		{IP: net.ParseIP("::1")},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	addr, err := dialAny(ctx, addrs, port)

	if err == nil {
		t.Fatal("dialAny() error = nil, want an error because no address is listening")
	}
	if addr.String() != "127.0.0.1" {
		t.Errorf("dialAny() address = %q, want the first address, %q", addr.String(), "127.0.0.1")
	}
	if got := classifyDialError(err); got != CheckRefused {
		t.Errorf("classifyDialError(err) = %q, want %q (error: %v)", got, CheckRefused, err)
	}
}
