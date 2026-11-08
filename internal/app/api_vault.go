// api_vault.go is the tools of the master password: its state, setting it,
// unlocking and locking.
package app

var apiVault = []tool{
	{
		name:   "vault.status",
		desc:   "Answers whether a master password seals the saved passwords, whether this run has it, and how many passwords it protects.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name: "vault.set",
		desc: "Turns the master password on or off: on seals every saved password with it, off seals them with this Windows account again.",
		schema: obj(map[string]any{
			"password": prop("string", "The master password; needed when turning it on."),
			"on":       prop("boolean", "Whether passwords are sealed with a master password."),
		}, "on"),
		fn: func(a *App, args map[string]any) (any, error) {
			if err := a.SetVault(argStr(args, "password"), argBool(args, "on")); err != nil {
				return nil, err
			}
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name:   "vault.unlock",
		desc:   "Gives this run the master password, checked against a password it sealed.",
		schema: obj(map[string]any{"password": prop("string", "The master password.")}, "password"),
		fn: func(a *App, args map[string]any) (any, error) {
			if err := a.UnlockVault(argStr(args, "password")); err != nil {
				return nil, err
			}
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
	{
		name:   "vault.lock",
		desc:   "Forgets the master password until it is given again.",
		schema: obj(map[string]any{}),
		fn: func(a *App, args map[string]any) (any, error) {
			a.LockVault()
			return map[string]any{"vault": a.vaultState()}, nil
		},
	},
}
