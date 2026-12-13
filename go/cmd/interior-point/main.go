// Process wiring for the interior-point CLI: argv, stdin, stdout/stderr, and the exit code.
//
// @jts-adapter JTSOpCmd — jtsop (org.locationtech.jtstest.cmd.JTSOpCmd) is the prior art; the code is original, nothing is ported.
package main

import (
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/sanak/interior-point/go/internal/cli"
)

func main() {
	// A non-UTF-8 argument becomes U+FFFD, so it ends up a usage error rather than invalid text downstream.
	argv := make([]string, 0, len(os.Args)-1)
	for _, arg := range os.Args[1:] {
		argv = append(argv, strings.ToValidUTF8(arg, "�"))
	}
	readStdin := func() (string, error) {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", err
		}
		if !utf8.Valid(data) {
			return "", errors.New("stream did not contain valid UTF-8")
		}
		return string(data), nil
	}
	os.Exit(cli.Run(argv, os.Stdout, os.Stderr, readStdin))
}
