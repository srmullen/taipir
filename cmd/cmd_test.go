package cmd

import (
	"bytes"

	"github.com/spf13/cobra"
)

// executeCommand creates a root command, appends any extra subcommands,
// sets the given args, captures stdout+stderr, and returns both.
func executeCommand(args []string, subcommands ...*cobra.Command) (stdout string, stderr string, err error) {
	root := NewRootCommand()
	for _, sub := range subcommands {
		root.AddCommand(sub)
	}

	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}
