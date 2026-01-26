package scclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pkg/errors"
)

type Client struct {
	url       string
	conn      *websocket.Conn
	writeMu   sync.Mutex
	mu        sync.Mutex
	nextID    int
	pending   map[int]chan ackResponse
	onPublish func(channel string, data interface{})
	onRaw     func(message string)
	closed    chan struct{}
	closeOnce sync.Once
}

type ackResponse struct {
	data interface{}
	err  interface{}
}

type handshakePayload struct {
	AuthToken *string `json:"authToken"`
}

type emitEvent struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data"`
	Cid   int         `json:"cid"`
}

type channelPayload struct {
	Channel string      `json:"channel"`
	Data    interface{} `json:"data,omitempty"`
}

func New(url string) *Client {
	return &Client{
		url:     url,
		nextID:  1,
		pending: make(map[int]chan ackResponse),
		closed:  make(chan struct{}),
	}
}

func (c *Client) Connect(ctx context.Context) error {
	dialer := websocket.Dialer{Proxy: http.ProxyFromEnvironment}
	conn, _, err := dialer.DialContext(ctx, c.url, nil)
	if err != nil {
		return errors.Wrap(err, "dial socketcluster")
	}
	c.conn = conn

	go c.readLoop()

	// Send handshake without waiting for ack.
	if err := c.sendEvent("#handshake", handshakePayload{AuthToken: nil}); err != nil {
		return errors.Wrap(err, "send handshake")
	}
	return nil
}

func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		close(c.closed)
	})
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *Client) EmitAck(ctx context.Context, event string, data interface{}) (interface{}, error) {
	cid, ackCh := c.registerPending()
	if err := c.sendEventWithCID(event, data, cid); err != nil {
		c.removePending(cid)
		return nil, err
	}

	select {
	case <-ctx.Done():
		c.removePending(cid)
		return nil, ctx.Err()
	case <-c.closed:
		c.removePending(cid)
		return nil, errors.New("connection closed")
	case resp := <-ackCh:
		if resp.err != nil {
			return nil, fmt.Errorf("ack error: %v", resp.err)
		}
		return resp.data, nil
	}
}

func (c *Client) Subscribe(ctx context.Context, channel string) error {
	if channel == "" {
		return errors.New("channel is required")
	}
	_, err := c.EmitAck(ctx, "#subscribe", channelPayload{Channel: channel})
	if err != nil {
		// Some servers do not ack subscribe; ignore context timeout if we already sent.
		if errors.Is(err, context.DeadlineExceeded) {
			return nil
		}
		return err
	}
	return nil
}

func (c *Client) OnPublish(handler func(channel string, data interface{})) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onPublish = handler
}

func (c *Client) OnRaw(handler func(message string)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onRaw = handler
}

func (c *Client) readLoop() {
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			_ = c.Close()
			return
		}

		c.mu.Lock()
		rawHandler := c.onRaw
		c.mu.Unlock()
		if rawHandler != nil {
			rawHandler(string(message))
		}

		if string(message) == "#1" {
			_ = c.sendRaw("#2")
			continue
		}

		var payload interface{}
		if err := json.Unmarshal(message, &payload); err != nil {
			continue
		}
		obj, ok := payload.(map[string]interface{})
		if !ok || obj == nil {
			continue
		}

		eventName, _ := obj["event"].(string)
		if eventName == "#publish" {
			c.handlePublish(obj["data"])
			continue
		}

		rid := parseInt(obj["rid"])
		if rid != 0 {
			c.handleAck(rid, obj["data"], obj["error"])
			continue
		}
	}
}

func (c *Client) handlePublish(data interface{}) {
	payload, ok := data.(map[string]interface{})
	if !ok {
		return
	}
	channel, _ := payload["channel"].(string)
	if channel == "" {
		return
	}

	c.mu.Lock()
	handler := c.onPublish
	c.mu.Unlock()

	if handler != nil {
		handler(channel, payload["data"])
	}
}

func (c *Client) handleAck(rid int, data interface{}, err interface{}) {
	c.mu.Lock()
	ackCh, ok := c.pending[rid]
	if ok {
		delete(c.pending, rid)
	}
	c.mu.Unlock()

	if ok {
		ackCh <- ackResponse{data: data, err: err}
	}
}

func (c *Client) registerPending() (int, chan ackResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cid := c.nextID
	c.nextID++
	ackCh := make(chan ackResponse, 1)
	c.pending[cid] = ackCh
	return cid, ackCh
}

func (c *Client) removePending(cid int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending, cid)
}

func (c *Client) sendEvent(event string, data interface{}) error {
	cid := c.nextCID()
	return c.sendEventWithCID(event, data, cid)
}

func (c *Client) nextCID() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	cid := c.nextID
	c.nextID++
	return cid
}

func (c *Client) sendEventWithCID(event string, data interface{}, cid int) error {
	msg := emitEvent{Event: event, Data: data, Cid: cid}
	payload, err := json.Marshal(msg)
	if err != nil {
		return errors.Wrap(err, "marshal event")
	}
	return c.sendRawBytes(payload)
}

func (c *Client) sendRaw(message string) error {
	return c.sendRawBytes([]byte(message))
}

func (c *Client) sendRawBytes(message []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.conn == nil {
		return errors.New("connection is nil")
	}
	c.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return c.conn.WriteMessage(websocket.TextMessage, message)
}

func parseInt(value interface{}) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case int64:
		return int(typed)
	}
	return 0
}
