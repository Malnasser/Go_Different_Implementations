package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

type Transaction struct {
	AccountID string `json:"account_id"`
	Type      string `json:"type"`
	Amount    int64  `json:"amount"`
}

func main() {
	file, err := os.Open("trx.json")
	if err != nil {
		fmt.Println("Error opeening file")
		return
	}

	defer file.Close()

	var transactions []Transaction
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&transactions)
	if err != nil {
		fmt.Println("Error decoding JSON:", err)
		return
	}

	accounts := make(map[string]int64)
	for _, trx := range transactions {
		switch trx.Type {
		case "deposit":
			accounts[trx.AccountID] += trx.Amount
		case "withdrawal":
			if accounts[trx.AccountID] < trx.Amount {
				log.Fatal("insufficient funds for account %v" + trx.AccountID)
			}
			accounts[trx.AccountID] -= trx.Amount
		default:
			log.Fatal("unknown transactions type: " + trx.Type)
		}
	}

	for key, value := range accounts {
		fmt.Printf("Account %v balance : %v\n", key, value)
	}
}
