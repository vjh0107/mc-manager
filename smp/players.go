package smp

import "context"

type Players struct{ c *Client }

func (p *Players) List(ctx context.Context) ([]Player, error) {
	var out []Player
	err := p.c.Call(ctx, "minecraft:players", nil, &out)
	return out, err
}

func (p *Players) Kick(ctx context.Context, players []KickPlayer) ([]Player, error) {
	var out []Player
	err := p.c.Call(ctx, "minecraft:players/kick", []any{players}, &out)
	return out, err
}

func (p *Players) KickByName(ctx context.Context, name, reason string) ([]Player, error) {
	kick := KickPlayer{Player: Named(name)}
	if reason != "" {
		kick.Message = Literal(reason)
	}
	return p.Kick(ctx, []KickPlayer{kick})
}
