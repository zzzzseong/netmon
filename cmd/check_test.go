package cmd

import (
	"io"
	"net"
	"strconv"
	"testing"

	"github.com/spf13/cobra"
)

// runCheck executes the check command with the given arguments.
func runCheck(args ...string) (*cobra.Command, error) {
	cmd := newCheckCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	return cmd, cmd.Execute()
}

// listenLocal opens a TCP listener on a free loopback port and returns it with its port.
func listenLocal(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen on loopback: %v", err)
	}
	return ln, strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
}

func TestCheckCmd_Open(t *testing.T) {
	ln, port := listenLocal(t)
	defer ln.Close()

	if _, err := runCheck("127.0.0.1", port); err != nil {
		t.Fatalf("check on an open port returned an error: %v", err)
	}
}

func TestCheckCmd_Refused(t *testing.T) {
	ln, port := listenLocal(t)
	ln.Close()

	cmd, err := runCheck("127.0.0.1", port)
	if err == nil {
		t.Fatal("check on a closed port should return an error so the process exits 1")
	}
	if !cmd.SilenceErrors {
		t.Error("the verdict line already reports the failure; cobra's Error line should be silenced")
	}
}

func TestCheckCmd_InvalidPort(t *testing.T) {
	cmd, err := runCheck("127.0.0.1", "http")
	if err == nil {
		t.Fatal("a non-numeric port should be rejected")
	}
	if cmd.SilenceErrors {
		t.Error("argument errors must still be printed")
	}
}

func TestCheckCmd_InvalidHost(t *testing.T) {
	cmd, err := runCheck("bad host!", "80")
	if err == nil {
		t.Fatal("an invalid hostname should be rejected")
	}
	if cmd.SilenceErrors {
		t.Error("argument errors must still be printed")
	}
}
