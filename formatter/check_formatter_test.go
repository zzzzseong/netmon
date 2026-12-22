package formatter

import (
	"errors"
	"strings"
	"testing"
	"time"

	"netmon/utils"
)

func TestCheckFormatter_Format(t *testing.T) {
	tests := []struct {
		name    string
		result  utils.CheckResult
		want    []string
		notWant []string
	}{
		{
			name: "open shows resolved ip and elapsed time",
			result: utils.CheckResult{
				Host: "example.com", Port: 443, RemoteIP: "93.184.216.34",
				Status: utils.CheckOpen, Elapsed: 12 * time.Millisecond,
			},
			want: []string{"✓", "OPEN", "example.com:443", "(93.184.216.34)", "12ms"},
		},
		{
			name: "refused on an ip host does not repeat the ip",
			result: utils.CheckResult{
				Host: "127.0.0.1", Port: 9, RemoteIP: "127.0.0.1",
				Status: utils.CheckRefused, Error: errors.New("connection refused"),
			},
			want:    []string{"✗", "REFUSED", "127.0.0.1:9", "port is closed"},
			notWant: []string{"(127.0.0.1)"},
		},
		{
			name: "timeout names the limit",
			result: utils.CheckResult{
				Host: "10.255.255.1", Port: 80, RemoteIP: "10.255.255.1",
				Status: utils.CheckTimeout, Timeout: 3 * time.Second, Error: errors.New("i/o timeout"),
			},
			want: []string{"✗", "TIMEOUT", "10.255.255.1:80", "within 3s"},
		},
		{
			name: "dns failure has no ip to show",
			result: utils.CheckResult{
				Host: "nope.invalid", Port: 80,
				Status: utils.CheckDNSFail, Error: errors.New("no such host"),
			},
			want:    []string{"✗", "DNS FAIL", "nope.invalid:80", "could not resolve"},
			notWant: []string{"("},
		},
		{
			name: "other failures show the underlying error",
			result: utils.CheckResult{
				Host: "example.com", Port: 80,
				Status: utils.CheckFailed, Error: errors.New("network is unreachable"),
			},
			want: []string{"✗", "FAILED", "network is unreachable"},
		},
		{
			name: "ipv6 literal is bracketed",
			result: utils.CheckResult{
				Host: "::1", Port: 80, RemoteIP: "::1",
				Status: utils.CheckOpen, Elapsed: time.Millisecond,
			},
			want:    []string{"[::1]:80"},
			notWant: []string{"(::1)"},
		},
	}

	f := NewCheckFormatter()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := f.Format(tt.result)
			for _, s := range tt.want {
				if !strings.Contains(output, s) {
					t.Errorf("output should contain %q, got:\n%s", s, output)
				}
			}
			for _, s := range tt.notWant {
				if strings.Contains(output, s) {
					t.Errorf("output should not contain %q, got:\n%s", s, output)
				}
			}
			if strings.Contains(output, "\n") {
				t.Errorf("output should be a single line, got:\n%s", output)
			}
		})
	}
}
