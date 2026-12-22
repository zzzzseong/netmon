package utils

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"
)

// DefaultCheckTimeout is how long a TCP connectivity check waits before giving up.
const DefaultCheckTimeout = 3 * time.Second

// CheckStatus is the outcome of a TCP connectivity check.
type CheckStatus string

const (
	CheckOpen    CheckStatus = "OPEN"     // Connection established
	CheckRefused CheckStatus = "REFUSED"  // Host answered, port is closed
	CheckTimeout CheckStatus = "TIMEOUT"  // No answer within the timeout
	CheckDNSFail CheckStatus = "DNS FAIL" // Hostname could not be resolved
	CheckFailed  CheckStatus = "FAILED"   // Any other error
)

// CheckResult contains the result of a TCP connectivity check.
type CheckResult struct {
	Host     string        // Host as given by the user
	Port     int           // Port as given by the user
	RemoteIP string        // IP actually dialed, empty when unknown (e.g. DNS failure)
	Status   CheckStatus   // Outcome of the attempt
	Elapsed  time.Duration // Time the attempt took
	Timeout  time.Duration // Timeout that was applied
	Error    error         // Dial error, nil when Status is CheckOpen
}

// ParsePort parses a TCP port number given as plain digits.
// Returns an error unless it is a number from 1 to 65535.
func ParsePort(s string) (int, error) {
	invalid := fmt.Errorf("invalid port: %q (must be a number from 1 to 65535)", s)

	// Digits only: strconv.Atoi alone would also accept a leading sign.
	if s == "" {
		return 0, invalid
	}
	for _, char := range s {
		if char < '0' || char > '9' {
			return 0, invalid
		}
	}

	port, err := strconv.Atoi(s)
	if err != nil || port < 1 || port > 65535 {
		return 0, invalid
	}
	return port, nil
}

// CheckTCP checks whether a TCP connection can be opened to host:port.
// The timeout covers DNS resolution as well as the connection itself.
func CheckTCP(host string, port int, timeout time.Duration) CheckResult {
	result := CheckResult{
		Host:    host,
		Port:    port,
		Timeout: timeout,
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	startTime := time.Now()

	// Resolve first, so the address reported is one that was really dialed
	addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err == nil {
		var addr net.IPAddr
		addr, err = dialAny(ctx, addrs, port)
		result.RemoteIP = addr.String()
	}
	result.Elapsed = time.Since(startTime)

	if err != nil {
		result.Status = classifyDialError(err)
		result.Error = err
		return result
	}

	result.Status = CheckOpen
	return result
}

// dialAny dials every address at the same time and returns the first one that accepts,
// closing the connection right away. A host name can resolve to several addresses; dialing
// them one after another would spend the whole timeout on a dead one before reaching a live one.
// If no address accepts, it returns the first address together with its error.
func dialAny(ctx context.Context, addrs []net.IPAddr, port int) (net.IPAddr, error) {
	var dialer net.Dialer
	errs := make([]error, len(addrs))
	done := make(chan int, len(addrs))

	for i, addr := range addrs {
		go func() {
			conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(addr.String(), strconv.Itoa(port)))
			if err == nil {
				conn.Close()
			}
			errs[i] = err
			done <- i
		}()
	}

	for range addrs {
		if i := <-done; errs[i] == nil {
			return addrs[i], nil
		}
	}
	return addrs[0], errs[0]
}

// classifyDialError maps a dial error to a CheckStatus.
// DNS errors are checked first because a DNS timeout also reports Timeout().
func classifyDialError(err error) CheckStatus {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return CheckDNSFail
	}

	if errors.Is(err, errConnRefused) {
		return CheckRefused
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return CheckTimeout
	}

	return CheckFailed
}
