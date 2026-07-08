package mcmanager

import (
	"context"
	"os"
	"strconv"
	"time"

	"github.com/posener/complete"

	"junhyung.kr/mc-manager/smp"
)

func completionOptions() smp.Options {
	port, err := strconv.Atoi(os.Getenv("MANAGEMENT_SERVER_PORT"))
	if err != nil {
		port = 25585
	}
	host := os.Getenv("MANAGEMENT_SERVER_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	return smp.Options{
		Host:   host,
		Port:   port,
		Secret: os.Getenv("MANAGEMENT_SERVER_SECRET"),
		TLS:    os.Getenv("MANAGEMENT_SERVER_TLS") == "true",
	}
}

func predict(fn func(context.Context, *smp.Client) []string) []string {
	opts := completionOptions()
	if opts.Secret == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	client, err := smp.Dial(ctx, opts)
	if err != nil {
		return nil
	}
	defer client.Close()
	return fn(ctx, client)
}

func playerNames(players []smp.Player) []string {
	names := make([]string, 0, len(players))
	for _, p := range players {
		if p.Name != "" {
			names = append(names, p.Name)
		} else if p.ID != "" {
			names = append(names, p.ID)
		}
	}
	return names
}

func predictOnlinePlayers(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		players, err := c.Players.List(ctx)
		if err != nil {
			return nil
		}
		return playerNames(players)
	})
}

func predictOperators(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		ops, err := c.Operators.List(ctx)
		if err != nil {
			return nil
		}
		players := make([]smp.Player, len(ops))
		for i, op := range ops {
			players[i] = op.Player
		}
		return playerNames(players)
	})
}

func predictBannedPlayers(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		bans, err := c.Bans.List(ctx)
		if err != nil {
			return nil
		}
		players := make([]smp.Player, len(bans))
		for i, b := range bans {
			players[i] = b.Player
		}
		return playerNames(players)
	})
}

func predictBannedIPs(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		bans, err := c.IPBans.List(ctx)
		if err != nil {
			return nil
		}
		ips := make([]string, len(bans))
		for i, b := range bans {
			ips[i] = b.IP
		}
		return ips
	})
}

func predictAllowlisted(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		players, err := c.Allowlist.List(ctx)
		if err != nil {
			return nil
		}
		return playerNames(players)
	})
}

func predictGamerules(complete.Args) []string {
	return predict(func(ctx context.Context, c *smp.Client) []string {
		rules, err := c.GameRules.List(ctx)
		if err != nil {
			return nil
		}
		keys := make([]string, len(rules))
		for i, r := range rules {
			keys[i] = r.Key
		}
		return keys
	})
}

func settingNames() []string {
	return []string{
		smp.SettingAutosave,
		smp.SettingDifficulty,
		smp.SettingEnforceAllowlist,
		smp.SettingUseAllowlist,
		smp.SettingMaxPlayers,
		smp.SettingPauseWhenEmptySeconds,
		smp.SettingPlayerIdleTimeout,
		smp.SettingAllowFlight,
		smp.SettingMOTD,
		smp.SettingSpawnProtectionRadius,
		smp.SettingForceGameMode,
		smp.SettingGameMode,
		smp.SettingViewDistance,
		smp.SettingSimulationDistance,
		smp.SettingAcceptTransfers,
		smp.SettingStatusHeartbeatInterval,
		smp.SettingOperatorUserPermissionLevel,
		smp.SettingHideOnlinePlayers,
		smp.SettingStatusReplies,
		smp.SettingEntityBroadcastRange,
	}
}
