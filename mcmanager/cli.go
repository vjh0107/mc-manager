package mcmanager

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"github.com/posener/complete"
	"github.com/willabides/kongplete"

	"junhyung.kr/mc-manager/smp"
)

type CLI struct {
	Host     string        `help:"Management server host." default:"127.0.0.1" env:"MANAGEMENT_SERVER_HOST"`
	Port     int           `help:"Management server port." default:"25585" env:"MANAGEMENT_SERVER_PORT"`
	Secret   string        `help:"Management server secret (bearer token)." env:"MANAGEMENT_SERVER_SECRET"`
	TLS      bool          `help:"Connect over TLS (wss://)." env:"MANAGEMENT_SERVER_TLS"`
	Insecure bool          `help:"Skip TLS certificate verification."`
	Timeout  time.Duration `help:"Request timeout." default:"10s"`

	Players   PlayersCmd   `cmd:"" help:"List online players."`
	Kick      KickCmd      `cmd:"" help:"Kick a player."`
	Op        OpCmd        `cmd:"" help:"Grant operator status to a player."`
	Deop      DeopCmd      `cmd:"" help:"Revoke operator status from a player."`
	Ops       OpsCmd       `cmd:"" help:"List operators."`
	Allowlist AllowlistCmd `cmd:"" help:"Manage the allowlist."`
	Ban       BanCmd       `cmd:"" help:"Ban a player."`
	Pardon    PardonCmd    `cmd:"" help:"Unban a player."`
	Bans      BansCmd      `cmd:"" help:"List banned players."`
	BanIP     BanIPCmd     `cmd:"" name:"ban-ip" help:"Ban an IP address."`
	PardonIP  PardonIPCmd  `cmd:"" name:"pardon-ip" help:"Unban an IP address."`
	Save      SaveCmd      `cmd:"" help:"Save the world to disk."`
	Stop      StopCmd      `cmd:"" help:"Stop the server."`
	Say       SayCmd       `cmd:"" help:"Broadcast a system message."`
	Status    StatusCmd    `cmd:"" help:"Show server status."`
	Gamerule  GameruleCmd  `cmd:"" help:"Get or set a game rule."`
	Setting   SettingCmd   `cmd:"" help:"Get or set a server setting."`
	Watch     WatchCmd     `cmd:"" help:"Stream server notifications until interrupted."`
	Call      CallCmd      `cmd:"" help:"Invoke a raw JSON-RPC method."`

	InstallCompletions kongplete.InstallCompletions `cmd:"" help:"Print the shell completion install script."`

	Version kong.VersionFlag `name:"version" help:"Print version information and exit."`
}

func (c *CLI) dial(ctx context.Context) (*smp.Client, error) {
	return smp.Dial(ctx, smp.Options{
		Host:     c.Host,
		Port:     c.Port,
		Secret:   c.Secret,
		TLS:      c.TLS,
		Insecure: c.Insecure,
	})
}

func (c *CLI) with(fn func(context.Context, *smp.Client) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), c.Timeout)
	defer cancel()

	client, err := c.dial(ctx)
	if err != nil {
		return err
	}
	defer client.Close()

	return fn(ctx, client)
}

func Run(version, buildTime string) {
	var cli CLI
	parser, err := kong.New(&cli,
		kong.Name("mcmanager"),
		kong.Description("Minecraft Server Management Protocol client."),
		kong.Vars{"version": fmt.Sprintf("%s (built %s)", version, buildTime)},
		kong.UsageOnError(),
	)
	if err != nil {
		panic(err)
	}

	kongplete.Complete(parser,
		kongplete.WithPredictor("player_online", complete.PredictFunc(predictOnlinePlayers)),
		kongplete.WithPredictor("operator", complete.PredictFunc(predictOperators)),
		kongplete.WithPredictor("banned_player", complete.PredictFunc(predictBannedPlayers)),
		kongplete.WithPredictor("banned_ip", complete.PredictFunc(predictBannedIPs)),
		kongplete.WithPredictor("allowlisted", complete.PredictFunc(predictAllowlisted)),
		kongplete.WithPredictor("gamerule", complete.PredictFunc(predictGamerules)),
		kongplete.WithPredictor("setting", complete.PredictSet(settingNames()...)),
	)

	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)
	ctx.FatalIfErrorf(ctx.Run(&cli))
}
