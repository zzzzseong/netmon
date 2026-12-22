package cmd

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"netmon/formatter"
	"netmon/utils"
)

// newCheckCmd creates and returns the check command.
// It tries to open a TCP connection to a host and port and reports the outcome.
func newCheckCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check <host> <port>",
		Short: "Check TCP connectivity to a host and port",
		Long:  `Check whether a TCP connection can be opened to a host and port, like "telnet host port" but it reports the result and exits. Exits with code 1 unless the port is open.`,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]

			// Validate input: hostname or IP address
			if err := utils.ValidateHostname(host); err != nil {
				return fmt.Errorf("invalid hostname or IP address: %w", err)
			}

			port, err := utils.ParsePort(args[1])
			if err != nil {
				return err
			}

			result := utils.CheckTCP(host, port, utils.DefaultCheckTimeout)

			// Format and display the verdict
			fmtter := formatter.NewCheckFormatter()
			fmt.Println(fmtter.Format(result))

			if result.Status != utils.CheckOpen {
				// The verdict line already says what went wrong; return an error
				// only to exit with code 1, without cobra printing it again.
				cmd.SilenceErrors = true
				return errors.New("connectivity check failed")
			}

			return nil
		},
	}
}
