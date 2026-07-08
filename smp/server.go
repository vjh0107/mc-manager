package smp

import "context"

type Server struct{ c *Client }

func (s *Server) Status(ctx context.Context) (ServerState, error) {
	var out ServerState
	err := s.c.Call(ctx, "minecraft:server/status", nil, &out)
	return out, err
}

func (s *Server) Save(ctx context.Context, flush bool) (bool, error) {
	var saved bool
	err := s.c.Call(ctx, "minecraft:server/save", []any{flush}, &saved)
	return saved, err
}

func (s *Server) Stop(ctx context.Context) (bool, error) {
	var stopping bool
	err := s.c.Call(ctx, "minecraft:server/stop", nil, &stopping)
	return stopping, err
}

func (s *Server) SendSystemMessage(ctx context.Context, msg SystemMessage) (bool, error) {
	var sent bool
	err := s.c.Call(ctx, "minecraft:server/system_message", []any{msg}, &sent)
	return sent, err
}
