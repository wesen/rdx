package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk/scclient"
	"github.com/pkg/errors"
)

func runDebugRaw(ctx context.Context, settings *DebugRawSettings) error {
	client := scclient.New(normalizeSocketClusterURL(settings.Server))
	if err := client.Connect(ctx); err != nil {
		return err
	}
	defer client.Close()

	rawCh := make(chan string, 256)
	client.OnRaw(func(message string) {
		select {
		case rawCh <- message:
		default:
		}
	})

	if !settings.NoSubscribe {
		ack, err := client.EmitAck(ctx, "login", "monitor")
		if err != nil {
			return errors.Wrap(err, "login socketcluster")
		}
		channel := settings.Channel
		if ack != nil {
			channel = fmt.Sprint(ack)
		}
		if channel == "" {
			channel = "log"
		}
		if err := client.Subscribe(ctx, channel); err != nil {
			return errors.Wrap(err, "subscribe channel")
		}
	}

	writer := io.Writer(os.Stdout)

	limit := settings.WaitForCount
	count := 0

	loopCtx := ctx
	var cancel context.CancelFunc
	if settings.TimeoutSeconds > 0 {
		loopCtx, cancel = context.WithTimeout(ctx, time.Duration(settings.TimeoutSeconds)*time.Second)
		defer cancel()
	}

	for {
		select {
		case <-loopCtx.Done():
			return handleTailDone(loopCtx)
		case message := <-rawCh:
			if message == "" {
				continue
			}
			_, err := io.WriteString(writer, message+"\n")
			if err != nil {
				return errors.Wrap(err, "write raw frame")
			}
			count++
			if limit > 0 && count >= limit {
				return nil
			}
		}
	}
}
