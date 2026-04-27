package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"github.com/gorilla/websocket"
)

func main() {
	log.Fatal(sendToAlchemy())
}

type Request struct {
	ID      int64  `json:"id"`
	JSONRpc string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type EthBlockResponse struct {
	Jsonrpc string `json:"jsonrpc"`
	Method  string `json:"method"`
	Params  struct {
		Subscription string `json:"subscription"`
		Result       struct {
			From                 string `json:"from"`
			To                   string `json:"to"`
			Input                string `json:"input"`
			Gas                  string `json:"gas"`
			GasPrice             string `json:"gasPrice"`
			Nonce                string `json:"nonce"`
			Value                string `json:"value"`
			Type                 string `json:"type"`
			V                    string `json:"v"`
			R                    string `json:"r"`
			S                    string `json:"s"`
			Hash                 string `json:"hash"`
			ChainID              string `json:"chainId"`
			MaxPriorityFeePerGas string `json:"maxPriorityFeePerGas"`
			MaxFeePerGas         string `json:"maxFeePerGas"`
			YParity              string `json:"yParity"`
			AccessList           []any  `json:"accessList"`
		} `json:"result"`
	} `json:"params"`
}

func sendToAlchemy() error {
	apiKey := os.Getenv("ALCHEMY_API_KEY")
	const ethURLFmt = "wss://eth-mainnet.g.alchemy.com/v2/%s"
	mainnetURL := fmt.Sprintf(ethURLFmt, apiKey)
	conn, _, err := websocket.DefaultDialer.Dial(mainnetURL, nil)
	if err != nil {
		return err
	}

	defer conn.Close()

	err = conn.WriteJSON(Request{ID: 1, JSONRpc: "2.0", Method: "eth_subscribe", Params: []any{"alchemy_pendingTransactions", true}})
	if err != nil {
		return err
	}

	for {
		_, p, err := conn.ReadMessage()
		if err != nil {
			log.Printf("[err] %s\n", err)
			continue
		}

		var res EthBlockResponse
		err = json.Unmarshal(p, &res)
		if err != nil {
			log.Printf("[err] %s\n", err)
			continue
		}

		log.Printf("%s\n", res)

	}
}

func (e EthBlockResponse) String() string {
	r := e.Params.Result

	// value hex → ETH
	valueHex := strings.TrimPrefix(r.Value, "0x")
	valueBig, _ := new(big.Int).SetString(valueHex, 16)
	eth := new(big.Float).Quo(
		new(big.Float).SetInt(valueBig),
		big.NewFloat(1e18),
	)

	// gas hex → decimal
	gasBig, hasErr := new(big.Int).SetString(strings.TrimPrefix(r.Gas, "0x"), 16)
	if hasErr {
		gasBig = big.NewInt(0)
	}
	maxFeeBig, _ := new(big.Int).SetString(strings.TrimPrefix(r.MaxFeePerGas, "0x"), 16)
	costWei := new(big.Int).Mul(gasBig, maxFeeBig)
	costEth := new(big.Float).Quo(
		new(big.Float).SetInt(costWei),
		big.NewFloat(1e18),
	)

	return fmt.Sprintf(
		"hash:  %s\n"+
			"from:  %s\n"+
			"to:    %s\n"+
			"value: %s ETH\n"+
			"gas:   %s\n"+
			"nonce: %s\n"+
			"cost: %s\n",
		r.Hash,
		r.From,
		r.To,
		eth.Text('f', 6),
		gasBig.String(),
		r.Nonce,
		costEth.Text('f', 8),
	)
}
