package smp

import "context"

const (
	SettingAutosave                    = "autosave"
	SettingDifficulty                  = "difficulty"
	SettingEnforceAllowlist            = "enforce_allowlist"
	SettingUseAllowlist                = "use_allowlist"
	SettingMaxPlayers                  = "max_players"
	SettingPauseWhenEmptySeconds       = "pause_when_empty_seconds"
	SettingPlayerIdleTimeout           = "player_idle_timeout"
	SettingAllowFlight                 = "allow_flight"
	SettingMOTD                        = "motd"
	SettingSpawnProtectionRadius       = "spawn_protection_radius"
	SettingForceGameMode               = "force_game_mode"
	SettingGameMode                    = "game_mode"
	SettingViewDistance                = "view_distance"
	SettingSimulationDistance          = "simulation_distance"
	SettingAcceptTransfers             = "accept_transfers"
	SettingStatusHeartbeatInterval     = "status_heartbeat_interval"
	SettingOperatorUserPermissionLevel = "operator_user_permission_level"
	SettingHideOnlinePlayers           = "hide_online_players"
	SettingStatusReplies               = "status_replies"
	SettingEntityBroadcastRange        = "entity_broadcast_range"
)

type Settings struct{ c *Client }

func (s *Settings) Get(ctx context.Context, name string, result any) error {
	return s.c.Call(ctx, "minecraft:serversettings/"+name, nil, result)
}

func (s *Settings) Set(ctx context.Context, name string, value any, result any) error {
	return s.c.Call(ctx, "minecraft:serversettings/"+name+"/set", []any{value}, result)
}

func (s *Settings) Difficulty(ctx context.Context) (Difficulty, error) {
	var d Difficulty
	err := s.Get(ctx, SettingDifficulty, &d)
	return d, err
}

func (s *Settings) SetDifficulty(ctx context.Context, d Difficulty) error {
	return s.Set(ctx, SettingDifficulty, d, nil)
}

func (s *Settings) GameMode(ctx context.Context) (GameMode, error) {
	var m GameMode
	err := s.Get(ctx, SettingGameMode, &m)
	return m, err
}

func (s *Settings) SetGameMode(ctx context.Context, m GameMode) error {
	return s.Set(ctx, SettingGameMode, m, nil)
}

func (s *Settings) MaxPlayers(ctx context.Context) (int, error) {
	var n int
	err := s.Get(ctx, SettingMaxPlayers, &n)
	return n, err
}

func (s *Settings) SetMaxPlayers(ctx context.Context, n int) error {
	return s.Set(ctx, SettingMaxPlayers, n, nil)
}

func (s *Settings) MOTD(ctx context.Context) (string, error) {
	var m string
	err := s.Get(ctx, SettingMOTD, &m)
	return m, err
}

func (s *Settings) SetMOTD(ctx context.Context, motd string) error {
	return s.Set(ctx, SettingMOTD, motd, nil)
}
