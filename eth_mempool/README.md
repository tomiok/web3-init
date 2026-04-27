# mempool-monitor

A minimal Ethereum mempool monitor written in pure Go.
No geth. No node. Just a WebSocket connection to Alchemy and raw JSON.

## What it does

Connects to Ethereum mainnet via WebSocket and listens to pending transactions
in real time — before they are confirmed in any block.

For each transaction it prints:

- Hash — unique identifier of the transaction
- From / To — sender and recipient addresses
- Value — ETH being transferred
- Gas — computational limit authorized by the sender
- Estimated cost — maximum fee the sender is willing to pay (gas × maxFeePerGas)
- Nonce — transaction counter for the sender's address

## Why this is interesting

The mempool is Ethereum's waiting room. Every transaction lives here before
a validator picks it up and includes it in a block. Watching it gives you a
real time view of what the network is doing — transfers, contract calls,
DEX swaps, NFT mints — before anyone else confirms them.

This is the foundation of MEV (Maximal Extractable Value): bots watch the
same mempool and race to front-run or back-run profitable transactions.

## Stack

- Go stdlib — encoding/json, math/big, strings
- github.com/gorilla/websocket — WebSocket connection
- Alchemy — hosted Ethereum node (free tier)

No go-ethereum. No external dependencies beyond the WebSocket library.

## Setup

1. Create a free account at alchemy.com
2. Create an app — Ethereum, Mainnet
3. Copy your API key

` + "```" + `sh
export ALCHEMY_KEY=your_api_key_here
` + "```" + `

## Run

` + "```" + `sh
go mod tidy
go run main.go
` + "```" + `

You will see transactions streaming in real time:

` + "```" + `
hash:  0xf3011c7b...
from:  0x505bde94...
to:    0x75ba9a52...
value: 0.000000 ETH
gas:   93410
costo: ~0.00041823 ETH
nonce: 50
` + "```" + `

## What each field means

| Field | Description |
|-------|-------------|
| hash | Unique tx identifier — searchable on Etherscan |
| from | Sender address — the account signing and paying |
| to | Recipient — a wallet or a smart contract |
| value | ETH transferred. Zero means a contract interaction |
| gas | Max computational units authorized. Simple transfer = 21000 |
| costo | gas × maxFeePerGas — maximum the sender pays in ETH |
| nonce | Tx counter for this address. Nonce 50 = 51st transaction ever sent |

## Notes

- **costo is an estimate** — the actual cost is known only after confirmation,
  when the receipt reveals the real gasUsed. In the mempool, max is all we have.
- Transactions with value 0 and a long input field are contract calls.
  The input encodes which function is being called and with what arguments.
- From and to can be the same address — a wallet sending to itself,
  usually to unstick a pending transaction by replacing it with higher gas.

---

*Part of a series of crypto infra projects built to learn Ethereum from the inside out.*
