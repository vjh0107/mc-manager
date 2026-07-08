package mcmanager

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strconv"

	"junhyung.kr/mc-manager/smp"
)

type GameruleCmd struct {
	Key   string `arg:"" predictor:"gamerule" help:"Game rule key."`
	Value string `arg:"" optional:"" help:"New value. Omit to read the current value."`
}

func (c *GameruleCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		if c.Value == "" {
			rules, err := client.GameRules.List(ctx)
			if err != nil {
				return err
			}
			for _, r := range rules {
				if r.Key == c.Key {
					fmt.Printf("%s = %s\n", r.Key, r.Value)
					return nil
				}
			}
			return fmt.Errorf("unknown game rule %q", c.Key)
		}

		rule, err := client.GameRules.Update(ctx, c.Key, parseScalar(c.Value))
		if err != nil {
			return err
		}
		fmt.Printf("%s = %s\n", rule.Key, rule.Value)
		return nil
	})
}

type SettingCmd struct {
	Name  string `arg:"" predictor:"setting" help:"Setting name (e.g. difficulty, max_players, motd)."`
	Value string `arg:"" optional:"" help:"New value. Omit to read the current value."`
}

func (c *SettingCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		if c.Value == "" {
			var raw json.RawMessage
			if err := client.Settings.Get(ctx, c.Name, &raw); err != nil {
				return err
			}
			fmt.Printf("%s = %s\n", c.Name, raw)
			return nil
		}

		var raw json.RawMessage
		if err := client.Settings.Set(ctx, c.Name, parseScalar(c.Value), &raw); err != nil {
			return err
		}
		fmt.Printf("%s = %s\n", c.Name, raw)
		return nil
	})
}

type WatchCmd struct{}

func (c *WatchCmd) Run(cli *CLI) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client, err := cli.dial(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	fmt.Fprintln(os.Stderr, "watching notifications (Ctrl-C to stop)")
	for {
		select {
		case <-ctx.Done():
			return nil
		case n := <-client.Notifications():
			if len(n.Params) > 0 {
				fmt.Printf("%s %s\n", n.Method, n.Params)
			} else {
				fmt.Println(n.Method)
			}
		}
	}
}

type CallCmd struct {
	Method string `arg:"" help:"JSON-RPC method (e.g. minecraft:server/status)."`
	Params string `arg:"" optional:"" help:"Positional params as a JSON array. Defaults to []."`
}

func (c *CallCmd) Run(cli *CLI) error {
	return cli.with(func(ctx context.Context, client *smp.Client) error {
		var params []any
		if c.Params != "" {
			if err := json.Unmarshal([]byte(c.Params), &params); err != nil {
				return fmt.Errorf("params must be a JSON array: %w", err)
			}
		}
		var result json.RawMessage
		if err := client.Call(ctx, c.Method, params, &result); err != nil {
			return err
		}
		if len(result) == 0 {
			return nil
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, result, "", "  "); err != nil {
			fmt.Println(string(result))
			return nil
		}
		fmt.Println(pretty.String())
		return nil
	})
}

func parseScalar(s string) any {
	switch s {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}
