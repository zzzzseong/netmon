package formatter

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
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
			name: "open shows the dialed address and elapsed time",
			result: utils.CheckResult{
				Host: "example.com", Port: 443, RemoteIP: "93.184.216.34",
				Status: utils.CheckOpen, Elapsed: 12 * time.Millisecond,
			},
			want:    []string{"Connectivity Check: example.com:443", "Status:", "✓ OPEN", "Address:", "93.184.216.34:443", "Time:", "12ms"},
			notWant: []string{"Reason:"},
		},
		{
			name: "refused explains why instead of showing a time",
			result: utils.CheckResult{
				Host: "127.0.0.1", Port: 9, RemoteIP: "127.0.0.1",
				Status: utils.CheckRefused, Error: errors.New("connection refused"),
			},
			want:    []string{"Connectivity Check: 127.0.0.1:9", "✗ REFUSED", "Address:", "Reason:", "port is closed"},
			notWant: []string{"Time:"},
		},
		{
			name: "timeout names the limit",
			result: utils.CheckResult{
				Host: "10.255.255.1", Port: 80, RemoteIP: "10.255.255.1",
				Status: utils.CheckTimeout, Timeout: 3 * time.Second, Error: errors.New("i/o timeout"),
			},
			want: []string{"✗ TIMEOUT", "10.255.255.1:80", "Reason:", "within 3s"},
		},
		{
			name: "dns failure has no address to show",
			result: utils.CheckResult{
				Host: "nope.invalid", Port: 80,
				Status: utils.CheckDNSFail, Error: errors.New("no such host"),
			},
			want:    []string{"Connectivity Check: nope.invalid:80", "✗ DNS FAIL", "Reason:", "could not resolve"},
			notWant: []string{"Address:"},
		},
		{
			name: "other failures show the underlying error",
			result: utils.CheckResult{
				Host: "example.com", Port: 80, RemoteIP: "93.184.216.34",
				Status: utils.CheckFailed, Error: errors.New("network is unreachable"),
			},
			want: []string{"✗ FAILED", "Reason:", "network is unreachable"},
		},
		{
			name: "ipv6 addresses are bracketed",
			result: utils.CheckResult{
				Host: "::1", Port: 80, RemoteIP: "::1",
				Status: utils.CheckOpen, Elapsed: time.Millisecond,
			},
			want: []string{"Connectivity Check: [::1]:80", "Address:"},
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
			if !strings.Contains(output, "╭") || !strings.Contains(output, "╰") {
				t.Errorf("output should be wrapped in a rounded box, got:\n%s", output)
			}
		})
	}
}

func TestCheckFormatter_Format_LongReasonStaysInsideBox(t *testing.T) {
	result := utils.CheckResult{
		Host: "example.com", Port: 8443, RemoteIP: "2001:db8::1",
		Status: utils.CheckFailed,
		Error:  errors.New("dial tcp [2001:db8::1]:8443: connect: no route to host, and a tail long enough that it has to wrap onto another line"),
	}

	output := NewCheckFormatter().Format(result)

	for _, line := range strings.Split(output, "\n") {
		if w := lipgloss.Width(line); w > checkBoxWidth {
			t.Errorf("line is %d columns wide, want at most %d:\n%s", w, checkBoxWidth, output)
			break
		}
	}
	// Wrapping breaks between words, so look for single words from both ends of the message.
	for _, word := range []string{"[2001:db8::1]:8443:", "another"} {
		if !strings.Contains(output, word) {
			t.Errorf("output should keep the whole error text, missing %q:\n%s", word, output)
		}
	}
}
