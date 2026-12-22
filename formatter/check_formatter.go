package formatter

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"netmon/style"
	"netmon/utils"
)

// checkBoxWidth is the preferred outer width of the connectivity check box, including borders.
const checkBoxWidth = 62

// CheckFormatter formats TCP connectivity check results.
type CheckFormatter struct{}

// NewCheckFormatter creates a new CheckFormatter instance.
func NewCheckFormatter() *CheckFormatter {
	return &CheckFormatter{}
}

// Format formats a connectivity check result as an info box:
// the target, the verdict, the address that was dialed, and either the time it took or why it failed.
func (f *CheckFormatter) Format(result utils.CheckResult) string {
	var builder strings.Builder
	port := strconv.Itoa(result.Port)

	// Header
	headerStyle := lipgloss.NewStyle().
		Foreground(style.SecondaryColor).
		Bold(true)
	builder.WriteString(headerStyle.Render("🔌 Connectivity Check: " + net.JoinHostPort(result.Host, port)))
	builder.WriteString("\n\n")

	// Status
	symbol, color := "✗", style.DangerColor
	if result.Status == utils.CheckOpen {
		symbol, color = "✓", style.SuccessColor
	}
	statusStyle := lipgloss.NewStyle().Foreground(color).Bold(true)
	builder.WriteString(style.LabelStyle.Render("Status:"))
	builder.WriteString(statusStyle.Render(fmt.Sprintf("%s %s", symbol, result.Status)))
	builder.WriteString("\n")

	// Address that was dialed (unknown when the name did not resolve)
	if result.RemoteIP != "" {
		builder.WriteString(style.LabelStyle.Render("Address:"))
		builder.WriteString(style.ValueStyle.Render(net.JoinHostPort(result.RemoteIP, port)))
		builder.WriteString("\n")
	}

	// Time on success, reason on failure
	if result.Status == utils.CheckOpen {
		builder.WriteString(style.LabelStyle.Render("Time:"))
		builder.WriteString(style.ValueStyle.Render(fmt.Sprintf("%dms", result.Elapsed.Milliseconds())))
	} else {
		var reason string
		switch result.Status {
		case utils.CheckRefused:
			reason = "reached the host, but the port is closed\n(or a firewall rejected it)"
		case utils.CheckTimeout:
			reason = fmt.Sprintf("no response within %s\n(firewall drop, host down, or routing issue)", result.Timeout)
		case utils.CheckDNSFail:
			reason = "could not resolve hostname"
		default:
			reason = result.Error.Error()
		}

		// Give the reason its own column so wrapped lines stay aligned under the value.
		// Inside the box: 2 border + 4 padding columns are taken, then the label.
		reasonWidth := fitWidth(checkBoxWidth) - 6 - style.LabelStyle.GetWidth()
		reasonStyle := lipgloss.NewStyle().Foreground(style.SubtleColor).Width(reasonWidth)
		builder.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
			style.LabelStyle.Render("Reason:"),
			reasonStyle.Render(reason),
		))
	}

	return style.InfoBoxStyle.Width(fitWidth(checkBoxWidth) - 2).Render(builder.String())
}
