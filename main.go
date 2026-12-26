// Command yup-wc counts lines, words and bytes.
package main

import (
	"github.com/gloo-foo/cli"

	"github.com/yupsh/yup-wc/program"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() { cli.Main(program.New(), version, cli.ThisProcess()) }
