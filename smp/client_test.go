package smp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type mockServer struct {
	t       *testing.T
	handler func(method string, params []json.RawMessage) any
	authHdr string
	notify  []string
}

func (m *mockServer) start() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.authHdr = r.Header.Get("Authorization")
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			m.t.Errorf("accept: %v", err)
			return
		}
		defer c.Close(websocket.StatusNormalClosure, "")
		ctx := r.Context()

		for {
			_, data, err := c.Read(ctx)
			if err != nil {
				return
			}
			var req struct {
				ID     uint64            `json:"id"`
				Method string            `json:"method"`
				Params []json.RawMessage `json:"params"`
			}
			if err := json.Unmarshal(data, &req); err != nil {
				m.t.Errorf("decode request: %v", err)
				return
			}

			result := m.handler(req.Method, req.Params)
			resp, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result})
			if err := c.Write(ctx, websocket.MessageText, resp); err != nil {
				return
			}
			for _, n := range m.notify {
				c.Write(ctx, websocket.MessageText, []byte(n))
			}
			m.notify = nil
		}
	}))
}

func dialMock(t *testing.T, srv *httptest.Server) *Client {
	t.Helper()
	u := strings.TrimPrefix(srv.URL, "http://")
	host, port, _ := strings.Cut(u, ":")
	p, err := strconv.Atoi(port)
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client, err := Dial(ctx, Options{Host: host, Port: p, Secret: "test-secret"})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return client
}

func TestOperatorAddWireFormat(t *testing.T) {
	var gotMethod string
	var gotParams []json.RawMessage
	m := &mockServer{
		t: t,
		handler: func(method string, params []json.RawMessage) any {
			gotMethod, gotParams = method, params
			return []Operator{{Player: Named("Steve"), PermissionLevel: 4}}
		},
	}
	srv := m.start()
	defer srv.Close()

	client := dialMock(t, srv)
	defer client.Close()

	ctx := context.Background()
	ops, err := client.Operators.Add(ctx, []Operator{{Player: Named("Steve"), PermissionLevel: 4}})
	if err != nil {
		t.Fatal(err)
	}

	if gotMethod != "minecraft:operators/add" {
		t.Errorf("method = %q", gotMethod)
	}
	if len(gotParams) != 1 {
		t.Fatalf("params len = %d, want 1 (positional array of one array)", len(gotParams))
	}
	var arr []Operator
	if err := json.Unmarshal(gotParams[0], &arr); err != nil {
		t.Fatalf("params[0] not an operator array: %v", err)
	}
	if len(arr) != 1 || arr[0].Player.Name != "Steve" || arr[0].PermissionLevel != 4 {
		t.Errorf("params[0] = %+v", arr)
	}
	if len(ops) != 1 || ops[0].Player.Name != "Steve" {
		t.Errorf("result = %+v", ops)
	}
	if m.authHdr != "Bearer test-secret" {
		t.Errorf("auth header = %q", m.authHdr)
	}
}

func TestStatusDirectResult(t *testing.T) {
	m := &mockServer{
		t: t,
		handler: func(method string, params []json.RawMessage) any {
			return ServerState{Started: true, Players: []Player{Named("Alex")}, Version: Version{Name: "1.21.9", Protocol: 800}}
		},
	}
	srv := m.start()
	defer srv.Close()

	client := dialMock(t, srv)
	defer client.Close()

	state, err := client.Server.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !state.Started || state.Version.Name != "1.21.9" || len(state.Players) != 1 {
		t.Errorf("state = %+v", state)
	}
}

func TestNotificationDelivery(t *testing.T) {
	m := &mockServer{
		t:       t,
		handler: func(method string, params []json.RawMessage) any { return []Player{} },
		notify:  []string{`{"jsonrpc":"2.0","method":"minecraft:notification/players/joined","params":{"player":{"name":"Steve","id":"abc"}}}`},
	}
	srv := m.start()
	defer srv.Close()

	client := dialMock(t, srv)
	defer client.Close()

	if _, err := client.Players.List(context.Background()); err != nil {
		t.Fatal(err)
	}

	select {
	case n := <-client.Notifications():
		if n.Method != NotifyPlayerJoined {
			t.Fatalf("method = %q", n.Method)
		}
		var p Player
		if err := n.Param("player", &p); err != nil {
			t.Fatal(err)
		}
		if p.Name != "Steve" || p.ID != "abc" {
			t.Errorf("player = %+v", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no notification received")
	}
}
