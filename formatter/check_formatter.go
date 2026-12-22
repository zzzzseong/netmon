package formatter

import (
	"fmt"
	"net"
	"strconv"

	"github.com/charmbracelet/lipgloss"
	"netmon/style"
	"netmon/utils"
)

// CheckFormatter formats TCP connectivity check results.
type CheckFormatter struct{}

// NewCheckFormatter creates a new CheckFormatter instance.
func NewCheckFormatter() *CheckFormatter {
	return &CheckFormatter{}
}

// Format formats a connectivity check result as a single line:
// verdict, target address, resolved IP (when it adds information) and a short explanation.
func (f *CheckFormatter) Format(result utils.CheckResult) string {
	symbol, color := "✗", style.DangerColor
	if result.Status == utils.CheckOpen {
		symbol, color = "✓", style.SuccessColor
	}
	verdictStyle := lipgloss.NewStyle().Foreground(color).Bold(true)
	subtleStyle := lipgloss.NewStyle().Foreground(style.SubtleColor)

	var detail string
	switch result.Status {
	case utils.CheckOpen:
		detail = fmt.Sprintf("%dms", result.Elapsed.Milliseconds())
	case utils.CheckRefused:
		detail = "reached the host, but the port is closed (or a firewall rejected it)"
	case utils.CheckTimeout:
		detail = fmt.Sprintf("no response within %s (firewall drop, host down, or routing issue)", result.Timeout)
	case utils.CheckDNSFail:
		detail = "could not resolve hostname"
	default:
		detail = result.Error.Error()
	}

	line := verdictStyle.Render(fmt.Sprintf("%s %-8s", symbol, result.Status))
	line += "  " + net.JoinHostPort(result.Host, strconv.Itoa(result.Port))

	// Show the dialed IP only when the user gave a name, not an IP
	if result.RemoteIP != "" && !utils.IsIPAddress(result.Host) {
		line += " " + subtleStyle.Render("("+result.RemoteIP+")")
	}

	return line + "  " + subtleStyle.Render(detail)
}
