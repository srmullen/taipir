package cmd

import (
	"bytes"
	"io"

	"github.com/spf13/cobra"
)

// executeCommand creates a root command, appends any extra subcommands,
// sets the given args, captures stdout+stderr, and returns both.
func executeCommand(args []string, subcommands ...*cobra.Command) (stdout string, stderr string, err error) {
	return executeCommandWithStdin(nil, args, subcommands...)
}

// executeCommandWithStdin is like executeCommand but injects a custom stdin reader.
func executeCommandWithStdin(stdin io.Reader, args []string, subcommands ...*cobra.Command) (stdout string, stderr string, err error) {
	root := NewRootCommand()
	for _, sub := range subcommands {
		root.AddCommand(sub)
	}

	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	if stdin != nil {
		root.SetIn(stdin)
	}
	root.SetArgs(args)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}
