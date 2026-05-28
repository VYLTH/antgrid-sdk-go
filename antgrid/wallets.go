package antgrid

import "fmt"

// WalletsService handles wallet operations.
type WalletsService struct {
	client *Client
}

// Create generates a new wallet.
func (s *WalletsService) Create(params CreateWalletParams) (*Wallet, error) {
	var w Wallet
	if err := s.client.post("/wallets", params, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// List returns all wallets.
func (s *WalletsService) List() ([]Wallet, error) {
	var wallets []Wallet
	if err := s.client.get("/wallets", nil, &wallets); err != nil {
		return nil, err
	}
	return wallets, nil
}

// Get returns a single wallet by ID.
func (s *WalletsService) Get(walletID string) (*Wallet, error) {
	var w Wallet
	if err := s.client.get(fmt.Sprintf("/wallets/%s", walletID), nil, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// Export exports the private key for a wallet. Marks the wallet as exported.
func (s *WalletsService) Export(walletID string) (*ExportedKey, error) {
	var k ExportedKey
	if err := s.client.get(fmt.Sprintf("/wallets/%s/export", walletID), nil, &k); err != nil {
		return nil, err
	}
	return &k, nil
}

// Destroy permanently deletes a wallet and wipes its key.
func (s *WalletsService) Destroy(walletID string) error {
	return s.client.delete(fmt.Sprintf("/wallets/%s", walletID), nil)
}

// Sign signs a raw transaction without broadcasting.
func (s *WalletsService) Sign(walletID string, params SignParams) (*SignResult, error) {
	var r SignResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/sign", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Send signs and broadcasts a transaction.
func (s *WalletsService) Send(walletID string, params SignParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/send", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Swap executes a token swap intent.
func (s *WalletsService) Swap(walletID string, params SwapParams) (*TransactionResult, error) {
	if params.SlippageBps == 0 {
		params.SlippageBps = 50
	}
	if params.DeadlineSeconds == 0 {
		params.DeadlineSeconds = 300
	}
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/swap", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Stake stakes tokens via a protocol.
func (s *WalletsService) Stake(walletID string, params StakeParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/stake", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Unstake unstakes tokens.
func (s *WalletsService) Unstake(walletID string, params StakeParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/unstake", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Lend supplies collateral to a lending protocol.
func (s *WalletsService) Lend(walletID string, params LendParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/lend", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Borrow borrows against collateral.
func (s *WalletsService) Borrow(walletID string, params LendParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/borrow", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Repay repays a loan.
func (s *WalletsService) Repay(walletID string, params LendParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/repay", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Bridge bridges tokens to another chain.
func (s *WalletsService) Bridge(walletID string, params BridgeParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/bridge", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Approve approves token spending.
func (s *WalletsService) Approve(walletID string, params ApproveParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/approve", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// DeployStatus checks whether the wallet's on-chain contract is deployed.
func (s *WalletsService) DeployStatus(walletID string) (*DeployStatus, error) {
	var d DeployStatus
	if err := s.client.get(fmt.Sprintf("/wallets/%s/deploy-status", walletID), nil, &d); err != nil {
		return nil, err
	}
	return &d, nil
}

// Deploy deploys the wallet contract on-chain (TON).
func (s *WalletsService) Deploy(walletID string) (*DeployResult, error) {
	var r DeployResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/deploy", walletID), struct{}{}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Balance returns the on-chain native balance for a wallet.
func (s *WalletsService) Balance(walletID string) (*WalletBalance, error) {
	var b WalletBalance
	if err := s.client.get(fmt.Sprintf("/wallets/%s/balance", walletID), nil, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// Transfer sends a simple token or native transfer.
func (s *WalletsService) Transfer(walletID string, params TransferParams) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/transfer", walletID), params, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Execute signs and broadcasts a pre-built transaction.
// txBase64 is the base64-encoded unsigned transaction message.
// Use this when /swap returns token_not_routable — build the tx yourself and hand it here.
func (s *WalletsService) Execute(walletID string, txBase64 string) (*TransactionResult, error) {
	var r TransactionResult
	if err := s.client.post(fmt.Sprintf("/wallets/%s/execute", walletID), map[string]string{"transaction": txBase64}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
