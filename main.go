// Command spoke is one binary that behaves as many unix tools. It dispatches
// on the name it was invoked under, busybox style, so that loki can install
// `grep`, `sort`, `wc` and friends as symlinks to this one file.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Unanimous-Inc/spoke/internal/grep"
)

type tool struct {
	name    string
	main    func(argv []string, stdin io.Reader, stdout, stderr io.Writer, prog string) int
	summary string
}

var tools = []tool{
	{"grep", grep.Main, "print lines matching a pattern"},
}

// names lists every applet name spoke can be installed under.
func names() []string {
	out := make([]string, 0, len(tools))
	for _, t := range tools {
		out = append(out, t.name)
	}
	sort.Strings(out)
	return out
}

func lookup(name string) (tool, bool) {
	for _, t := range tools {
		if t.name == name {
			return t, true
		}
	}
	return tool{}, false
}

func main() {
	prog := filepath.Base(os.Args[0])
	args := os.Args[1:]
	if t, ok := lookup(prog); ok {
		os.Exit(t.main(args, os.Stdin, os.Stdout, os.Stderr, prog))
	}
	// Invoked as `spoke`: the first word names the tool.
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "%s: which applet?\n", prog)
		usage(os.Stderr)
		os.Exit(2)
	}
	switch args[0] {
	case "--list":
		for _, n := range names() {
			fmt.Println(n)
		}
		os.Exit(0)
	case "--help", "-h", "help":
		usage(os.Stdout)
		os.Exit(0)
	case "--version":
		fmt.Println("spoke 0.1.0")
		os.Exit(0)
	}
	t, ok := lookup(args[0])
	if !ok {
		fmt.Fprintf(os.Stderr, "%s: %s: no such applet\n", prog, args[0])
		os.Exit(127)
	}
	os.Exit(t.main(args[1:], os.Stdin, os.Stdout, os.Stderr, args[0]))
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "Usage: spoke APPLET [ARG]...\n\nOne binary, many names. Invoke it as ")
	fmt.Fprintf(w, "the tool's own name (a symlink) or pass the name first.\n\n")
	fmt.Fprintf(w, "Applets:\n")
	for _, t := range tools {
		fmt.Fprintf(w, "  %-10s %s\n", t.name, t.summary)
	}
	fmt.Fprintf(w, "\nFiles starting at %s\n", strings.Join(names(), ", "))
}
