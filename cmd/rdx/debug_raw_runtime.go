package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-go-golems/rdx/pkg/rtk/scclient"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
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
	var yamlEncoder *yaml.Encoder
	if settings.YamlOutput {
		yamlEncoder = yaml.NewEncoder(writer)
		yamlEncoder.SetIndent(2)
		defer yamlEncoder.Close()
	}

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
			if yamlEncoder != nil {
				if err := writeRawYAML(yamlEncoder, message); err != nil {
					return errors.Wrap(err, "write raw frame")
				}
			} else {
				_, err := io.WriteString(writer, message+"\n")
				if err != nil {
					return errors.Wrap(err, "write raw frame")
				}
			}
			count++
			if limit > 0 && count >= limit {
				return nil
			}
		}
	}
}

func writeRawYAML(encoder *yaml.Encoder, message string) error {
	valueNode := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Value: message,
	}
	if strings.Contains(message, "\n") {
		valueNode.Style = yaml.LiteralStyle
	} else if len(message) >= 120 {
		valueNode.Style = yaml.FoldedStyle
	}
	node := &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{
				Kind:  yaml.ScalarNode,
				Value: "raw",
			},
			valueNode,
		},
	}
	return encoder.Encode(node)
}
