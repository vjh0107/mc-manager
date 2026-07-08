package smp

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/coder/websocket"
)

var ErrClosed = errors.New("smp: connection closed")

type Options struct {
	Host     string
	Port     int
	Secret   string
	TLS      bool
	Insecure bool
}

type Client struct {
	conn   *websocket.Conn
	nextID atomic.Uint64

	mu      sync.Mutex
	pending map[uint64]chan message

	notifications chan Notification
	done          chan struct{}
	closeOnce     sync.Once
	readErr       atomic.Pointer[error]

	Players   *Players
	Allowlist *Allowlist
	Operators *Operators
	Bans      *Bans
	IPBans    *IPBans
	Server    *Server
	Settings  *Settings
	GameRules *GameRules
}

func Dial(ctx context.Context, opts Options) (*Client, error) {
	if opts.Secret == "" {
		return nil, errors.New("smp: secret is required")
	}

	scheme := "ws"
	if opts.TLS {
		scheme = "wss"
	}
	u := url.URL{Scheme: scheme, Host: net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port))}

	dialOpts := &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + opts.Secret}},
	}
	if opts.Insecure {
		dialOpts.HTTPClient = &http.Client{
			Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
		}
	}

	conn, _, err := websocket.Dial(ctx, u.String(), dialOpts)
	if err != nil {
		return nil, fmt.Errorf("smp: dial %s: %w", u.String(), err)
	}
	conn.SetReadLimit(1 << 22)

	c := &Client{
		conn:          conn,
		pending:       make(map[uint64]chan message),
		notifications: make(chan Notification, 128),
		done:          make(chan struct{}),
	}
	c.Players = &Players{c}
	c.Allowlist = &Allowlist{c}
	c.Operators = &Operators{c}
	c.Bans = &Bans{c}
	c.IPBans = &IPBans{c}
	c.Server = &Server{c}
	c.Settings = &Settings{c}
	c.GameRules = &GameRules{c}

	go c.readLoop()
	return c, nil
}

func (c *Client) Call(ctx context.Context, method string, params []any, result any) error {
	if params == nil {
		params = []any{}
	}
	id := c.nextID.Add(1)
	ch := make(chan message, 1)

	c.mu.Lock()
	c.pending[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
	}()

	body, err := json.Marshal(request{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return fmt.Errorf("smp: encode %s: %w", method, err)
	}
	if err := c.conn.Write(ctx, websocket.MessageText, body); err != nil {
		return fmt.Errorf("smp: write %s: %w", method, err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return c.err()
	case resp := <-ch:
		if resp.Error != nil {
			return resp.Error
		}
		if result != nil && len(resp.Result) > 0 {
			if err := json.Unmarshal(resp.Result, result); err != nil {
				return fmt.Errorf("smp: decode %s result: %w", method, err)
			}
		}
		return nil
	}
}

func (c *Client) Discover(ctx context.Context) (json.RawMessage, error) {
	var out json.RawMessage
	err := c.Call(ctx, "rpc.discover", nil, &out)
	return out, err
}

func (c *Client) Notifications() <-chan Notification { return c.notifications }

func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		c.conn.Close(websocket.StatusNormalClosure, "")
	})
	return nil
}

func (c *Client) readLoop() {
	defer close(c.done)
	for {
		_, data, err := c.conn.Read(context.Background())
		if err != nil {
			c.readErr.CompareAndSwap(nil, &err)
			return
		}

		var msg message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		if msg.ID == nil {
			select {
			case c.notifications <- Notification{Method: msg.Method, Params: msg.Params}:
			default:
			}
			continue
		}

		c.mu.Lock()
		ch := c.pending[*msg.ID]
		c.mu.Unlock()
		if ch != nil {
			ch <- msg
		}
	}
}

func (c *Client) err() error {
	if p := c.readErr.Load(); p != nil {
		return fmt.Errorf("smp: %w", *p)
	}
	return ErrClosed
}
