package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk"
	"github.com/pkg/errors"
	"github.com/sacOO7/socketcluster-client-go/scclient"
)

type socketClusterMonitor struct {
	client   scclient.Client
	messages chan *rtk.SocketClusterRelayMessage
}

func newSocketClusterMonitor(ctx context.Context, serverURL string) (*socketClusterMonitor, error) {
	url := normalizeSocketClusterURL(serverURL)
	log.SetOutput(io.Discard)
	client := scclient.New(url)

	connected := make(chan struct{})
	connectErr := make(chan error, 1)
	client.SetBasicListener(
		func(_ scclient.Client) { close(connected) },
		func(_ scclient.Client, err error) {
			if err != nil {
				connectErr <- err
			} else {
				connectErr <- errors.New("connection error")
			}
		},
		func(_ scclient.Client, err error) {
			if err != nil {
				connectErr <- err
			}
		},
	)

	go client.Connect()

	select {
	case <-connected:
	case err := <-connectErr:
		return nil, errors.Wrap(err, "connect socketcluster")
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	loginCh := make(chan string, 1)
	loginErr := make(chan error, 1)
	client.EmitAck("login", "monitor", func(_ string, err interface{}, data interface{}) {
		if err != nil {
			loginErr <- fmt.Errorf("login error: %v", err)
			return
		}
		if data == nil {
			loginErr <- errors.New("login returned empty channel")
			return
		}
		loginCh <- fmt.Sprint(data)
	})

	var channel string
	select {
	case channel = <-loginCh:
	case err := <-loginErr:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	if channel == "" {
		channel = "log"
	}

	client.Subscribe(channel)

	messageCh := make(chan *rtk.SocketClusterRelayMessage, 128)
	client.On(channel, func(_ string, data interface{}) {
		msg, err := rtk.ParseSocketClusterRelayMessage(data)
		if err != nil {
			return
		}
		select {
		case messageCh <- msg:
		default:
		}
	})

	return &socketClusterMonitor{
		client:   client,
		messages: messageCh,
	}, nil
}

func (m *socketClusterMonitor) Close() {
	// scclient v1.0.0 doesn't expose a disconnect method; process exit closes the socket.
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
