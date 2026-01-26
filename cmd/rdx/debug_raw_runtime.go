package main

import (
	"context"
	"encoding/json"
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
				if err := writeRawYAML(yamlEncoder, message, settings.NoDecodeJSON, settings.FilterPayload); err != nil {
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

func writeRawYAML(encoder *yaml.Encoder, message string, noDecode bool, filterPayload bool) error {
	var payload interface{}
	if err := json.Unmarshal([]byte(message), &payload); err != nil {
		node := wrapRawNode(message)
		applyStringStyles(node, false)
		return encoder.Encode(node)
	}
	if !noDecode {
		payload = decodeEmbeddedJSON(payload, filterPayload)
	} else if filterPayload {
		payload = filterPayloadFields(payload)
	}
	root := &yaml.Node{}
	if err := root.Encode(payload); err != nil {
		node := wrapRawNode(message)
		applyStringStyles(node, false)
		return encoder.Encode(node)
	}
	applyStringStyles(root, false)
	return encoder.Encode(root)
}

func wrapRawNode(message string) *yaml.Node {
	return &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{
				Kind:  yaml.ScalarNode,
				Value: "raw",
			},
			{
				Kind:  yaml.ScalarNode,
				Value: message,
			},
		},
	}
}

func decodeEmbeddedJSON(value interface{}, filterPayload bool) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if key == "payload" {
				if filterPayload {
					delete(typed, key)
					continue
				}
				if str, ok := child.(string); ok {
					var decoded interface{}
					if err := json.Unmarshal([]byte(str), &decoded); err == nil {
						typed[key] = decodeEmbeddedJSON(decoded, filterPayload)
						continue
					}
				}
				typed[key] = decodeEmbeddedJSON(child, filterPayload)
				continue
			}
			if key == "app" || key == "action" {
				if str, ok := child.(string); ok {
					var decoded interface{}
					if err := json.Unmarshal([]byte(str), &decoded); err == nil {
						typed[key] = decodeEmbeddedJSON(decoded, filterPayload)
						continue
					}
				}
			}
			typed[key] = decodeEmbeddedJSON(child, filterPayload)
		}
	case []interface{}:
		for idx, child := range typed {
			typed[idx] = decodeEmbeddedJSON(child, filterPayload)
		}
	}
	return value
}

func filterPayloadFields(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		for key, child := range typed {
			if key == "payload" {
				delete(typed, key)
				continue
			}
			typed[key] = filterPayloadFields(child)
		}
	case []interface{}:
		for idx, child := range typed {
			typed[idx] = filterPayloadFields(child)
		}
	}
	return value
}

func applyStringStyles(node *yaml.Node, inKey bool) {
	if node == nil {
		return
	}
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			applyStringStyles(node.Content[i], true)
			applyStringStyles(node.Content[i+1], false)
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			applyStringStyles(child, false)
		}
	case yaml.ScalarNode:
		if inKey {
			return
		}
		if strings.Contains(node.Value, "\n") {
			node.Style = yaml.LiteralStyle
		} else if len(node.Value) >= 120 {
			node.Style = yaml.FoldedStyle
		}
	}
}
