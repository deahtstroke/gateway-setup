package docker

import "github.com/moby/moby/client"

type Client struct {
	cli *client.Client
}

func NewClient()
