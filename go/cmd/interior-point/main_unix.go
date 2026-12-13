// Process wiring for the interior-point CLI: SIGPIPE handling on platforms that have it.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art; the code is original, nothing is ported.

//go:build !windows

package main

import (
	"os/signal"
	"syscall"
)

func init() {
	// A write to a closed stdout must fail with EPIPE so the CLI exits 1 as the Rust one does, not die on the signal.
	signal.Ignore(syscall.SIGPIPE)
}
