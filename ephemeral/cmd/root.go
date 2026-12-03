package cmd

import (
	"github.com/moby/moby/client"
	"github.com/spf13/cobra"
)

func NewRootCommand(cli *client.Client) *cobra.Command {
	c := &cobra.Command{
		Use:   "ephemeral",
		Short: "spin-up a short-lived Ignition Gateway",
	}

	c.AddCommand(newRunCommand(cli))
	return c
}
