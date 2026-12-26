// Command yup-wc counts lines, words and bytes.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-wc"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `wc [OPTION]... [FILE]...

Print newline, word, and byte counts for all FILEs together. A word is a
non-zero-length sequence of characters delimited by white space.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "wc",
		Summary:  "print newline, word, and byte counts",
		Synopsis: synopsis,
		Build:    cli.Filter(command.Wc),
		Flags: []cli.Flag[command.Settings]{
			cli.Bool("lines", "l", "print the newline counts", command.WcLines),
			cli.Bool("words", "w", "print the word counts", command.WcWords),
			cli.Bool("bytes", "c", "print the byte counts", command.WcBytes),
			cli.Bool("chars", "m", "print the character counts", command.WcChars),
			cli.Bool("max-line-length", "L", "print the maximum display width", command.WcMaxLineLength),
		},
	}
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
