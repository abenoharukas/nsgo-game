# Economy

`pkg/online/economy` is the provider-neutral wallet core for server-owned balances. It validates versioned currency definitions, applies caps, rejects insufficient spends, and makes grants, spends and exchanges idempotent with caller-supplied keys. Wrap it in a records-backed transaction and expose it through a service that authorizes player reads/spends separately from server grants.
