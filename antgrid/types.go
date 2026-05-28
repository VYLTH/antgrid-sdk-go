package antgrid

// Wallet represents an Antgrid-managed wallet.
type Wallet struct {
	ID          string  `json:"id"`
	Chain       string  `json:"chain"`
	Address     string  `json:"address"`
	Label       *string `json:"label,omitempty"`
	CreatedAt   string  `json:"created_at"`
	ExportedAt  *string `json:"exported_at,omitempty"`
	DestroyedAt *string `json:"destroyed_at,omitempty"`
}

// ApiKey represents an API key record.
type ApiKey struct {
	ID          string   `json:"id"`
	KeyPrefix   string   `json:"key_prefix"`
	Permissions []string `json:"permissions"`
	RateLimit   int      `json:"rate_limit"`
	Active      bool     `json:"active"`
	CreatedAt   string   `json:"created_at"`
	LastUsedAt  *string  `json:"last_used_at,omitempty"`
}

// AuditEntry represents an audit log entry.
type AuditEntry struct {
	ID        string                 `json:"id"`
	WalletID  *string                `json:"wallet_id,omitempty"`
	ApiKeyID  *string                `json:"api_key_id,omitempty"`
	Action    string                 `json:"action"`
	Chain     string                 `json:"chain"`
	TxHash    *string                `json:"tx_hash,omitempty"`
	Details   map[string]interface{} `json:"details,omitempty"`
	CreatedAt string                 `json:"created_at"`
}

// Usage represents billing usage for the current month.
type Usage struct {
	OrgID           string `json:"org_id"`
	Tier            string `json:"tier"`
	Month           string `json:"month"`
	Requests       int64  `json:"requests"`
	WalletsCreated  int    `json:"wallets_created"`
	TotalWallets    int    `json:"total_wallets"`
}

// SignResult is the response from a sign operation.
type SignResult struct {
	Signature string `json:"signature"`
	Chain     string `json:"chain"`
	WalletID  string `json:"wallet_id"`
}

// TransactionResult is the response from send/intent operations.
type TransactionResult struct {
	TxHash string `json:"tx_hash"`
	Chain  string `json:"chain"`
	Action string `json:"action"`
	Status string `json:"status"`
}

// DeployStatus is the response from checking wallet contract deployment status.
type DeployStatus struct {
	WalletID              string  `json:"wallet_id"`
	Chain                 string  `json:"chain"`
	Address               string  `json:"address"`
	NonBounceableAddress  *string `json:"non_bounceable_address,omitempty"`
	Deployed              bool    `json:"deployed"`
	Status                string  `json:"status"`
}

// DeployResult is the response from deploying a wallet contract on-chain.
type DeployResult struct {
	WalletID string `json:"wallet_id"`
	Chain    string `json:"chain"`
	Address  string `json:"address"`
	TxHash   string `json:"tx_hash"`
	Status   string `json:"status"`
}

// ExportedKey is the response from exporting a wallet's private key.
type ExportedKey struct {
	WalletID   string `json:"wallet_id"`
	Chain      string `json:"chain"`
	Address    string `json:"address"`
	PrivateKey string `json:"private_key"`
}

// CreateWalletParams are the parameters for creating a wallet.
type CreateWalletParams struct {
	Chain string `json:"chain"`
	Label string `json:"label,omitempty"`
}

// SignParams are the parameters for signing a transaction.
type SignParams struct {
	TxData string `json:"tx_data"`
	Chain  string `json:"chain,omitempty"`
}

// SwapParams are the parameters for a swap intent.
type SwapParams struct {
	FromToken       string `json:"from_token"`
	ToToken         string `json:"to_token"`
	Amount          string `json:"amount"`
	SlippageBps     int    `json:"slippage_bps,omitempty"`
	DeadlineSeconds int    `json:"deadline_seconds,omitempty"`
}

// StakeParams are the parameters for stake/unstake intents.
type StakeParams struct {
	Protocol string `json:"protocol"`
	Amount   string `json:"amount"`
}

// LendParams are the parameters for lend/borrow/repay intents.
type LendParams struct {
	Protocol string `json:"protocol"`
	Token    string `json:"token"`
	Amount   string `json:"amount"`
}

// BridgeParams are the parameters for a bridge intent.
type BridgeParams struct {
	ToChain string `json:"to_chain"`
	Token   string `json:"token"`
	Amount  string `json:"amount"`
}

// ApproveParams are the parameters for a token approval.
type ApproveParams struct {
	Token   string `json:"token"`
	Spender string `json:"spender"`
	Amount  string `json:"amount,omitempty"`
}

// TransferParams are the parameters for a simple transfer.
type TransferParams struct {
	To     string `json:"to"`
	Amount string `json:"amount"`
	Token  string `json:"token,omitempty"`
}

// WalletBalance is the response from a wallet balance query.
type WalletBalance struct {
	WalletID      string `json:"wallet_id"`
	Chain         string `json:"chain"`
	Address       string `json:"address"`
	NativeBalance string `json:"native_balance"`
	NativeSymbol  string `json:"native_symbol"`
}

// AuditParams are query parameters for the audit log.
type AuditParams struct {
	Limit    int    `json:"limit,omitempty"`
	Offset   int    `json:"offset,omitempty"`
	Action   string `json:"action,omitempty"`
	WalletID string `json:"wallet_id,omitempty"`
}
