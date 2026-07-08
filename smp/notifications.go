package smp

import "encoding/json"

type Notification struct {
	Method string
	Params json.RawMessage
}

const (
	NotifyServerStarted  = "minecraft:notification/server/started"
	NotifyServerStopping = "minecraft:notification/server/stopping"
	NotifyServerSaving   = "minecraft:notification/server/saving"
	NotifyServerSaved    = "minecraft:notification/server/saved"
	NotifyServerStatus   = "minecraft:notification/server/status"
	NotifyServerActivity = "minecraft:notification/server/activity"

	NotifyPlayerJoined = "minecraft:notification/players/joined"
	NotifyPlayerLeft   = "minecraft:notification/players/left"

	NotifyOperatorAdded   = "minecraft:notification/operators/added"
	NotifyOperatorRemoved = "minecraft:notification/operators/removed"

	NotifyAllowlistAdded   = "minecraft:notification/allowlist/added"
	NotifyAllowlistRemoved = "minecraft:notification/allowlist/removed"

	NotifyBanAdded   = "minecraft:notification/bans/added"
	NotifyBanRemoved = "minecraft:notification/bans/removed"

	NotifyIPBanAdded   = "minecraft:notification/ip_bans/added"
	NotifyIPBanRemoved = "minecraft:notification/ip_bans/removed"

	NotifyGameRuleUpdated = "minecraft:notification/gamerules/updated"
)

func (n Notification) Param(name string, out any) error {
	if len(n.Params) == 0 {
		return nil
	}
	switch n.Params[0] {
	case '[':
		var arr []json.RawMessage
		if err := json.Unmarshal(n.Params, &arr); err != nil {
			return err
		}
		if len(arr) == 0 {
			return nil
		}
		return json.Unmarshal(arr[0], out)
	case '{':
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(n.Params, &obj); err != nil {
			return err
		}
		if raw, ok := obj[name]; ok {
			return json.Unmarshal(raw, out)
		}
		return nil
	default:
		return json.Unmarshal(n.Params, out)
	}
}
