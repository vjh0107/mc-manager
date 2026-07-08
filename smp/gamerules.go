package smp

import "context"

type GameRules struct{ c *Client }

func (g *GameRules) List(ctx context.Context) ([]GameRule, error) {
	var out []GameRule
	err := g.c.Call(ctx, "minecraft:gamerules", nil, &out)
	return out, err
}

func (g *GameRules) Update(ctx context.Context, key string, value any) (GameRule, error) {
	var out GameRule
	rule := map[string]any{"key": key, "value": value}
	err := g.c.Call(ctx, "minecraft:gamerules/update", []any{rule}, &out)
	return out, err
}
