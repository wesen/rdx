package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk"
	"github.com/go-go-golems/rdx/pkg/rtk/scclient"
	"github.com/pkg/errors"
)

type socketClusterMonitor struct {
	client   *scclient.Client
	messages chan *rtk.SocketClusterRelayMessage
}

func newSocketClusterMonitor(ctx context.Context, serverURL string) (*socketClusterMonitor, error) {
	url := normalizeSocketClusterURL(serverURL)
	client := scclient.New(url)
	if err := client.Connect(ctx); err != nil {
		return nil, errors.Wrap(err, "connect socketcluster")
	}

	var channel string
	ack, err := client.EmitAck(ctx, "login", "monitor")
	if err != nil {
		return nil, errors.Wrap(err, "login socketcluster")
	}
	if ack != nil {
		channel = fmt.Sprint(ack)
	}

	if channel == "" {
		channel = "log"
	}

	messageCh := make(chan *rtk.SocketClusterRelayMessage, 128)
	client.OnPublish(func(ch string, data interface{}) {
		if ch != channel {
			return
		}
		msg, err := rtk.ParseSocketClusterRelayMessage(data)
		if err != nil {
			return
		}
		select {
		case messageCh <- msg:
		default:
		}
	})

	if err := client.Subscribe(ctx, channel); err != nil {
		return nil, errors.Wrap(err, "subscribe channel")
	}

	return &socketClusterMonitor{
		client:   client,
		messages: messageCh,
	}, nil
}

func (m *socketClusterMonitor) Close() {
	if m == nil || m.client == nil {
		return
	}
	_ = m.client.Close()
}

func normalizeSocketClusterURL(server string) string {
	if server == "" {
		return "ws://localhost:8000/socketcluster/"
	}
	if strings.Contains(server, "/socketcluster/") {
		return server
	}
	return strings.TrimRight(server, "/") + "/socketcluster/"
}

func socketClusterTimeout(ctx context.Context, timeoutSeconds int) (context.Context, context.CancelFunc) {
	if timeoutSeconds <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, time.Duration(timeoutSeconds)*time.Second)
}
