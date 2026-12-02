// osc52 reads data from files, arguments, or stdin, base64-encodes it, and
// writes an OSC 52 escape sequence so the terminal copies it to the clipboard.
//
// Equivalent to:
//   printf '\e]52;c;%s\a' "$(base64 -w0 FILE)"
//
// Usage:
//   cat file.txt | osc52
//   osc52 file.txt
//   osc52 -s p file.txt          # primary selection (X11)
//   osc52 - < file.txt           # explicit stdin
//   osc52 -tmux file.txt         # wrap for tmux passthrough
//   echo hello | osc52 -tmux
package main

import (
	"encoding/base64"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	selection := flag.String("s", "c", "OSC 52 selection: c (clipboard), p (primary), s (secondary), or 0-7 (cut buffers)")
	tmux := flag.Bool("tmux", false, "wrap the sequence in tmux DCS passthrough (needs 'set -g allow-passthrough on')")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [file ...]\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Reads from stdin if no files are given. Use '-' for stdin among files.")
		flag.PrintDefaults()
	}
	flag.Parse()

	data, err := readInput(flag.Args())
	if err != nil {
		fmt.Fprintln(os.Stderr, "osc52:", err)
		os.Exit(1)
	}

	seq := fmt.Sprintf("\x1b]52;%s;%s\a", *selection, base64.StdEncoding.EncodeToString(data))
	if *tmux {
		// Inside tmux DCS passthrough, every ESC in the payload must be doubled.
		inner := fmt.Sprintf("\x1b]52;%s;%s\a", *selection, base64.StdEncoding.EncodeToString(data))
		seq = "\x1bPtmux;" + strings.ReplaceAll(inner, "\x1b", "\x1b\x1b") + "\x1b\\"
	}

	if _, err := io.WriteString(os.Stdout, seq); err != nil {
		fmt.Fprintln(os.Stderr, "osc52:", err)
		os.Exit(1)
	}
}

// readInput gathers input from the given paths (or stdin when none are given).
// A "-" entry means stdin.
func readInput(args []string) ([]byte, error) {
	if len(args) == 0 {
		if !stdinIsPiped() {
			return nil, fmt.Errorf("no input: pass a file, '-' or pipe data in (see -h)")
		}
		return io.ReadAll(os.Stdin)
	}

	var buf []byte
	for _, arg := range args {
		var b []byte
		var err error
		if arg == "-" {
			b, err = io.ReadAll(os.Stdin)
		} else {
			b, err = os.ReadFile(arg)
		}
		if err != nil {
			return nil, err
		}
		buf = append(buf, b...)
	}
	return buf, nil
}

// stdinIsPiped reports whether stdin is a pipe or redirected file rather than a terminal.
func stdinIsPiped() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice == 0
}
