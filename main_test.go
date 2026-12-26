package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"one", "two"}, Stdin: stdin, Stdout: "5 10 22\n"},
		{Args: []string{"-l"}, Stdin: stdin, Stdout: "2\n"},
		{Args: []string{"-w", "one"}, Stdin: stdin, Stdout: "8\n"},
		{Args: []string{"-c", "one"}, Stdin: stdin, Stdout: "18\n"},
		{Args: []string{"-m", "one"}, Stdin: stdin, Stdout: "18\n"},
		{Args: []string{"-L", "one"}, Stdin: stdin, Stdout: "4\n"},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
