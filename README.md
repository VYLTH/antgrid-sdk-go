# Antgrid Go SDK

Official Go SDK for [Antgrid](https://antgrid.io) — managed key infrastructure for every chain.

## Install
```bash
go get github.com/VYLTH/antgrid-sdk-go/antgrid
```

## Usage
```go
package main

import (
    "fmt"
    antgrid "github.com/VYLTH/antgrid-sdk-go/antgrid"
)

func main() {
    client := antgrid.NewClient("sk_live_...", "ss_live_...")

    wallet, _ := client.Wallets.Create(antgrid.CreateWalletParams{
        Chain: "ethereum",
        Label: "strategy-1",
    })

    fmt.Println(wallet.Address)
}
```

The default API base URL is `https://api.antgrid.io/v1`. Override with `client.WithBaseURL(url)` if needed.

## License
MIT
