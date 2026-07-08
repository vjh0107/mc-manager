package mcmanager

import (
	"context"
	"fmt"
	"strings"

	"junhyung.kr/mc-manager/smp"
)

type PlayersCmd struct{}

func (c *PlayersCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		players, err := client.Players.List(ctx)
		if err != nil {
			return err
		}
		if len(players) == 0 {
			fmt.Println("no players online")
			return nil
		}
		for _, p := range players {
			fmt.Println(playerLabel(p))
		}
		return nil
	})
}

type KickCmd struct {
	Player  string `arg:"" predictor:"player_online" help:"Player name."`
	Message string `help:"Kick message shown to the player."`
}

func (c *KickCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		kicked, err := client.Players.KickByName(ctx, c.Player, c.Message)
		if err != nil {
			return err
		}
		fmt.Printf("kicked %d player(s)\n", len(kicked))
		return nil
	})
}

type OpCmd struct {
	Player string `arg:"" predictor:"player_online" help:"Player name."`
	Level  int    `help:"Permission level (1-4). Defaults to the server setting." default:"0"`
	Bypass bool   `help:"Allow bypassing the player limit."`
}

func (c *OpCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		op := smp.Operator{Player: smp.Named(c.Player), PermissionLevel: c.Level, BypassesPlayerLimit: c.Bypass}
		ops, err := client.Operators.Add(ctx, []smp.Operator{op})
		if err != nil {
			return err
		}
		fmt.Printf("opped %s (%d operator(s))\n", c.Player, len(ops))
		return nil
	})
}

type DeopCmd struct {
	Player string `arg:"" predictor:"operator" help:"Player name."`
}

func (c *DeopCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		ops, err := client.Operators.Remove(ctx, []smp.Player{smp.Named(c.Player)})
		if err != nil {
			return err
		}
		fmt.Printf("deopped %s (%d operator(s))\n", c.Player, len(ops))
		return nil
	})
}

type OpsCmd struct{}

func (c *OpsCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		ops, err := client.Operators.List(ctx)
		if err != nil {
			return err
		}
		if len(ops) == 0 {
			fmt.Println("no operators")
			return nil
		}
		for _, op := range ops {
			fmt.Printf("%s (level %d)\n", playerLabel(op.Player), op.PermissionLevel)
		}
		return nil
	})
}

type AllowlistCmd struct {
	Add    allowlistAddCmd    `cmd:"" help:"Add a player to the allowlist."`
	Remove allowlistRemoveCmd `cmd:"" help:"Remove a player from the allowlist."`
	List   allowlistListCmd   `cmd:"" help:"List allowlisted players."`
	Clear  allowlistClearCmd  `cmd:"" help:"Clear the allowlist."`
}

type allowlistAddCmd struct {
	Player string `arg:"" predictor:"player_online" help:"Player name."`
}

func (c *allowlistAddCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Allowlist.Add(ctx, []smp.Player{smp.Named(c.Player)})
		if err != nil {
			return err
		}
		fmt.Printf("added %s (%d allowlisted)\n", c.Player, len(list))
		return nil
	})
}

type allowlistRemoveCmd struct {
	Player string `arg:"" predictor:"allowlisted" help:"Player name."`
}

func (c *allowlistRemoveCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Allowlist.Remove(ctx, []smp.Player{smp.Named(c.Player)})
		if err != nil {
			return err
		}
		fmt.Printf("removed %s (%d allowlisted)\n", c.Player, len(list))
		return nil
	})
}

type allowlistListCmd struct{}

func (c *allowlistListCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Allowlist.List(ctx)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("allowlist empty")
			return nil
		}
		for _, p := range list {
			fmt.Println(playerLabel(p))
		}
		return nil
	})
}

type allowlistClearCmd struct{}

func (c *allowlistClearCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		if _, err := client.Allowlist.Clear(ctx); err != nil {
			return err
		}
		fmt.Println("allowlist cleared")
		return nil
	})
}

type BanCmd struct {
	Player string `arg:"" predictor:"player_online" help:"Player name."`
	Reason string `help:"Ban reason."`
}

func (c *BanCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Bans.Add(ctx, []smp.UserBan{{Player: smp.Named(c.Player), Reason: c.Reason}})
		if err != nil {
			return err
		}
		fmt.Printf("banned %s (%d banned)\n", c.Player, len(list))
		return nil
	})
}

type PardonCmd struct {
	Player string `arg:"" predictor:"banned_player" help:"Player name."`
}

func (c *PardonCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Bans.Remove(ctx, []smp.Player{smp.Named(c.Player)})
		if err != nil {
			return err
		}
		fmt.Printf("pardoned %s (%d banned)\n", c.Player, len(list))
		return nil
	})
}

type BansCmd struct{}

func (c *BansCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.Bans.List(ctx)
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Println("no bans")
			return nil
		}
		for _, b := range list {
			line := playerLabel(b.Player)
			if b.Reason != "" {
				line += ": " + b.Reason
			}
			fmt.Println(line)
		}
		return nil
	})
}

type BanIPCmd struct {
	IP     string `arg:"" predictor:"player_online" help:"IP address, or a player name to resolve their address."`
	Reason string `help:"Ban reason."`
	Player bool   `help:"Treat the argument as a connected player's name rather than an IP."`
}

func (c *BanIPCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		ban := smp.IncomingIPBan{Reason: c.Reason}
		if c.Player {
			p := smp.Named(c.IP)
			ban.Player = &p
		} else {
			ban.IP = c.IP
		}
		list, err := client.IPBans.Add(ctx, []smp.IncomingIPBan{ban})
		if err != nil {
			return err
		}
		fmt.Printf("banned %s (%d ip ban(s))\n", c.IP, len(list))
		return nil
	})
}

type PardonIPCmd struct {
	IP string `arg:"" predictor:"banned_ip" help:"IP address."`
}

func (c *PardonIPCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		list, err := client.IPBans.Remove(ctx, []string{c.IP})
		if err != nil {
			return err
		}
		fmt.Printf("pardoned %s (%d ip ban(s))\n", c.IP, len(list))
		return nil
	})
}

type SaveCmd struct {
	Flush bool `help:"Flush chunks to disk immediately." default:"true" negatable:""`
}

func (c *SaveCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		saved, err := client.Server.Save(ctx, c.Flush)
		if err != nil {
			return err
		}
		if saved {
			fmt.Println("saved")
		} else {
			fmt.Println("nothing to save")
		}
		return nil
	})
}

type StopCmd struct{}

func (c *StopCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		if _, err := client.Server.Stop(ctx); err != nil {
			return err
		}
		fmt.Println("stopping")
		return nil
	})
}

type SayCmd struct {
	Message []string `arg:"" help:"Message to broadcast."`
	Overlay bool     `help:"Show above the hotbar instead of in chat."`
	Player  []string `help:"Restrict to these players (repeatable)."`
}

func (c *SayCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		msg := smp.SystemMessage{
			Message: smp.Message{Literal: strings.Join(c.Message, " ")},
			Overlay: c.Overlay,
		}
		for _, name := range c.Player {
			msg.ReceivingPlayers = append(msg.ReceivingPlayers, smp.Named(name))
		}
		if _, err := client.Server.SendSystemMessage(ctx, msg); err != nil {
			return err
		}
		fmt.Println("sent")
		return nil
	})
}

type StatusCmd struct{}

func (c *StatusCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		state, err := client.Server.Status(ctx)
		if err != nil {
			return err
		}
		started := "starting"
		if state.Started {
			started = "running"
		}
		fmt.Printf("%s — %s (protocol %d)\n", started, state.Version.Name, state.Version.Protocol)
		fmt.Printf("players: %d\n", len(state.Players))
		for _, p := range state.Players {
			fmt.Println("  " + playerLabel(p))
		}
		return nil
	})
}

func playerLabel(p smp.Player) string {
	switch {
	case p.Name != "" && p.ID != "":
		return fmt.Sprintf("%s (%s)", p.Name, p.ID)
	case p.Name != "":
		return p.Name
	default:
		return p.ID
	}
}
