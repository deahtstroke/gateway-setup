package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/moby/moby/client"
)

func main() {
	cli, err := client.New()
	if err != nil {
		slog.Error("failed to create docker client", "error", err)
		os.Exit(1)
	}
	defer cli.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGQUIT, syscall.SIGKILL)
	defer cancel()

	res, err := cli.ImagePull(ctx, "inductiveautomation/ignition:8.3.10", client.ImagePullOptions{})
	if err != nil {
		slog.Error("failed to pull Ignition's image", "error", err)
		os.Exit(1)
	}

	// go func() {
	// 	for msg, err := range res.JSONMessages(ctx) {
	// 	}
	// }()
	//
	if err := res.Wait(ctx); err != nil {
		slog.Error("error while waiting for image to pull", "error", err)
		os.Exit(1)
	}
}
