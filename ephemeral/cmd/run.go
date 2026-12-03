package cmd

import (
	"log/slog"

	"github.com/moby/moby/client"
	"github.com/spf13/cobra"
)

func newRunCommand(cli *client.Client) *cobra.Command {
	c := &cobra.Command{
		Use:   "run [OPTIONS] ARGS...",
		Short: "Run the gateway with the specified version",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			res, err := cli.ImagePull(ctx, "inductiveautomation/ignition:8.3.10", client.ImagePullOptions{})
			if err != nil {
				slog.Error("failed to pull Ignition's image", "error", err)
				return err
			}

			if err := res.Wait(ctx); err != nil {
				slog.Error("error while waiting for image to pull", "error", err)
				return err
			}

			return nil
		},
	}
	return c
}
