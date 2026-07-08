package smp

import "context"

type Allowlist struct{ c *Client }

func (a *Allowlist) List(ctx context.Context) ([]Player, error) {
	return a.call(ctx, "minecraft:allowlist", nil)
}

func (a *Allowlist) Add(ctx context.Context, players []Player) ([]Player, error) {
	return a.call(ctx, "minecraft:allowlist/add", []any{players})
}

func (a *Allowlist) Remove(ctx context.Context, players []Player) ([]Player, error) {
	return a.call(ctx, "minecraft:allowlist/remove", []any{players})
}

func (a *Allowlist) Set(ctx context.Context, players []Player) ([]Player, error) {
	return a.call(ctx, "minecraft:allowlist/set", []any{players})
}

func (a *Allowlist) Clear(ctx context.Context) ([]Player, error) {
	return a.call(ctx, "minecraft:allowlist/clear", nil)
}

func (a *Allowlist) call(ctx context.Context, method string, params []any) ([]Player, error) {
	var out []Player
	err := a.c.Call(ctx, method, params, &out)
	return out, err
}

type Operators struct{ c *Client }

func (o *Operators) List(ctx context.Context) ([]Operator, error) {
	return o.call(ctx, "minecraft:operators", nil)
}

func (o *Operators) Add(ctx context.Context, ops []Operator) ([]Operator, error) {
	return o.call(ctx, "minecraft:operators/add", []any{ops})
}

func (o *Operators) Remove(ctx context.Context, players []Player) ([]Operator, error) {
	return o.call(ctx, "minecraft:operators/remove", []any{players})
}

func (o *Operators) Set(ctx context.Context, ops []Operator) ([]Operator, error) {
	return o.call(ctx, "minecraft:operators/set", []any{ops})
}

func (o *Operators) Clear(ctx context.Context) ([]Operator, error) {
	return o.call(ctx, "minecraft:operators/clear", nil)
}

func (o *Operators) call(ctx context.Context, method string, params []any) ([]Operator, error) {
	var out []Operator
	err := o.c.Call(ctx, method, params, &out)
	return out, err
}

type Bans struct{ c *Client }

func (b *Bans) List(ctx context.Context) ([]UserBan, error) {
	return b.call(ctx, "minecraft:bans", nil)
}

func (b *Bans) Add(ctx context.Context, bans []UserBan) ([]UserBan, error) {
	return b.call(ctx, "minecraft:bans/add", []any{bans})
}

func (b *Bans) Remove(ctx context.Context, players []Player) ([]UserBan, error) {
	return b.call(ctx, "minecraft:bans/remove", []any{players})
}

func (b *Bans) Set(ctx context.Context, bans []UserBan) ([]UserBan, error) {
	return b.call(ctx, "minecraft:bans/set", []any{bans})
}

func (b *Bans) Clear(ctx context.Context) ([]UserBan, error) {
	return b.call(ctx, "minecraft:bans/clear", nil)
}

func (b *Bans) call(ctx context.Context, method string, params []any) ([]UserBan, error) {
	var out []UserBan
	err := b.c.Call(ctx, method, params, &out)
	return out, err
}

type IPBans struct{ c *Client }

func (b *IPBans) List(ctx context.Context) ([]IPBan, error) {
	return b.call(ctx, "minecraft:ip_bans", nil)
}

func (b *IPBans) Add(ctx context.Context, bans []IncomingIPBan) ([]IPBan, error) {
	return b.call(ctx, "minecraft:ip_bans/add", []any{bans})
}

func (b *IPBans) Remove(ctx context.Context, ips []string) ([]IPBan, error) {
	return b.call(ctx, "minecraft:ip_bans/remove", []any{ips})
}

func (b *IPBans) Set(ctx context.Context, bans []IPBan) ([]IPBan, error) {
	return b.call(ctx, "minecraft:ip_bans/set", []any{bans})
}

func (b *IPBans) Clear(ctx context.Context) ([]IPBan, error) {
	return b.call(ctx, "minecraft:ip_bans/clear", nil)
}

func (b *IPBans) call(ctx context.Context, method string, params []any) ([]IPBan, error) {
	var out []IPBan
	err := b.c.Call(ctx, method, params, &out)
	return out, err
}
