package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// BlockstreamAPIResponse represents the response from Blockstream API
type BlockstreamAPIResponse struct {
	Address      string `json:"address"`
	ChainStats   Stats  `json:"chain_stats"`
	MempoolStats Stats  `json:"mempool_stats"`
}

// Stats represents transaction statistics
type Stats struct {
	FundedTxoCount int64 `json:"funded_txo_count"`
	FundedTxoSum   int64 `json:"funded_txo_sum"`
	SpentTxoCount  int64 `json:"spent_txo_count"`
	SpentTxoSum    int64 `json:"spent_txo_sum"`
	TxCount        int64 `json:"tx_count"`
}

// BlockchainInfoResponse represents response from blockchain.info API
type BlockchainInfoResponse struct {
	Hash160       string `json:"hash160"`
	Address       string `json:"address"`
	NTx           int64  `json:"n_tx"`
	NUnredeemed   int64  `json:"n_unredeemed"`
	TotalReceived int64  `json:"total_received"`
	TotalSent     int64  `json:"total_sent"`
	FinalBalance  int64  `json:"final_balance"`
}

// BitcoinBalance represents the balance information for a Bitcoin address
type BitcoinBalance struct {
	Address          string  `json:"address"`
	BalanceBTC       float64 `json:"balance_btc"`
	BalanceSatoshi   int64   `json:"balance_satoshi"`
	TotalReceived    int64   `json:"total_received"`
	TotalSent        int64   `json:"total_sent"`
	TransactionCount int64   `json:"transaction_count"`
	Provider         string  `json:"provider"`
}

// validateBitcoinAddress checks if the provided string is a valid Bitcoin address format
func validateBitcoinAddress(address string) bool {
	// Bitcoin address patterns:
	// Legacy (P2PKH): starts with 1, length 26-35
	// Script (P2SH): starts with 3, length 26-35
	// Bech32 (P2WPKH/P2WSH): starts with bc1, length varies

	// Legacy address pattern (Base58, starts with 1 or 3)
	legacyPattern := regexp.MustCompile(`^[13][a-km-zA-HJ-NP-Z1-9]{25,34}$`)

	// Bech32 address pattern (starts with bc1)
	bech32Pattern := regexp.MustCompile(`^bc1[a-z0-9]{39,59}$`)

	return legacyPattern.MatchString(address) || bech32Pattern.MatchString(address)
}

// satoshiToBTC converts satoshi to BTC
func satoshiToBTC(satoshi int64) float64 {
	return float64(satoshi) / 100000000.0
}

// makeHTTPRequest performs HTTP GET request with timeout and user agent
func makeHTTPRequest(url string) ([]byte, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Create request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Set user agent to avoid being blocked
	req.Header.Set("User-Agent", "Bitcoin-Balance-Checker/1.0")

	// Make request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return body, nil
}

// getBalanceFromBlockstream fetches balance using Blockstream API
func getBalanceFromBlockstream(address string) (*BitcoinBalance, error) {
	url := fmt.Sprintf("https://blockstream.info/api/address/%s", address)

	// Make HTTP request
	body, err := makeHTTPRequest(url)
	if err != nil {
		return nil, fmt.Errorf("Blockstream API error: %v", err)
	}

	// Parse JSON response
	var response BlockstreamAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse Blockstream response: %v", err)
	}

	// Calculate balance (funded - spent)
	confirmedBalance := response.ChainStats.FundedTxoSum - response.ChainStats.SpentTxoSum
	unconfirmedBalance := response.MempoolStats.FundedTxoSum - response.MempoolStats.SpentTxoSum
	totalBalance := confirmedBalance + unconfirmedBalance

	return &BitcoinBalance{
		Address:          address,
		BalanceBTC:       satoshiToBTC(totalBalance),
		BalanceSatoshi:   totalBalance,
		TotalReceived:    response.ChainStats.FundedTxoSum + response.MempoolStats.FundedTxoSum,
		TotalSent:        response.ChainStats.SpentTxoSum + response.MempoolStats.SpentTxoSum,
		TransactionCount: response.ChainStats.TxCount + response.MempoolStats.TxCount,
		Provider:         "Blockstream",
	}, nil
}

// getBalanceFromBlockchainInfo fetches balance using Blockchain.info API
func getBalanceFromBlockchainInfo(address string) (*BitcoinBalance, error) {
	url := fmt.Sprintf("https://blockchain.info/rawaddr/%s", address)

	// Make HTTP request
	body, err := makeHTTPRequest(url)
	if err != nil {
		return nil, fmt.Errorf("Blockchain.info API error: %v", err)
	}

	// Parse JSON response
	var response BlockchainInfoResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse Blockchain.info response: %v", err)
	}

	return &BitcoinBalance{
		Address:          address,
		BalanceBTC:       satoshiToBTC(response.FinalBalance),
		BalanceSatoshi:   response.FinalBalance,
		TotalReceived:    response.TotalReceived,
		TotalSent:        response.TotalSent,
		TransactionCount: response.NTx,
		Provider:         "Blockchain.info",
	}, nil
}

// getBitcoinBalance attempts to get balance from multiple APIs with fallback
func getBitcoinBalance(address string) (*BitcoinBalance, error) {
	// Validate address format first
	if !validateBitcoinAddress(address) {
		return nil, fmt.Errorf("invalid Bitcoin address format")
	}

	fmt.Printf("Checking balance for address: %s\n", address)

	// Try Blockstream API first (more reliable and doesn't have rate limits)
	fmt.Println("Trying Blockstream API...")
	balance, err := getBalanceFromBlockstream(address)
	if err == nil {
		return balance, nil
	}
	fmt.Printf("Blockstream API failed: %v\n", err)

	// Fallback to Blockchain.info API
	fmt.Println("Trying Blockchain.info API as fallback...")
	balance, err = getBalanceFromBlockchainInfo(address)
	if err == nil {
		return balance, nil
	}
	fmt.Printf("Blockchain.info API failed: %v\n", err)

	return nil, fmt.Errorf("all APIs failed to retrieve balance")
}

// formatBalance formats and displays the balance information
func formatBalance(balance *BitcoinBalance) {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("BITCOIN ADDRESS BALANCE")
	fmt.Println(strings.Repeat("=", 50))

	fmt.Printf("Address: %s\n", balance.Address)
	fmt.Printf("Provider: %s\n", balance.Provider)
	fmt.Println(strings.Repeat("-", 50))

	// Format balance with proper decimal places
	fmt.Printf("Balance: %.8f BTC\n", balance.BalanceBTC)
	fmt.Printf("Balance: %s satoshi\n", formatNumber(balance.BalanceSatoshi))

	// Additional statistics
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Total Received: %.8f BTC (%s satoshi)\n",
		satoshiToBTC(balance.TotalReceived), formatNumber(balance.TotalReceived))
	fmt.Printf("Total Sent: %.8f BTC (%s satoshi)\n",
		satoshiToBTC(balance.TotalSent), formatNumber(balance.TotalSent))
	fmt.Printf("Transaction Count: %d\n", balance.TransactionCount)

	// Balance status
	fmt.Println(strings.Repeat("-", 50))
	if balance.BalanceSatoshi > 0 {
		fmt.Println("Status: ✓ Address has funds")

		// Convert to other units for reference
		btcValue := balance.BalanceBTC
		if btcValue >= 1.0 {
			fmt.Printf("Large Balance: %.2f BTC\n", btcValue)
		} else if btcValue >= 0.001 {
			fmt.Printf("Medium Balance: %.3f mBTC\n", btcValue*1000)
		} else {
			fmt.Printf("Small Balance: %.0f satoshi\n", float64(balance.BalanceSatoshi))
		}
	} else {
		fmt.Println("Status: ✗ Address is empty")
	}

	fmt.Println(strings.Repeat("=", 50))
}

// formatNumber adds comma separators to large numbers
func formatNumber(n int64) string {
	str := strconv.FormatInt(n, 10)
	if len(str) <= 3 {
		return str
	}

	var result []byte
	for i, char := range []byte(str) {
		if i > 0 && (len(str)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, char)
	}
	return string(result)
}

// printUsage shows how to use the program
func printUsage() {
	fmt.Println("Bitcoin Balance Checker")
	fmt.Println("Usage: go run main.go <bitcoin_address>")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  go run main.go 1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa")
	fmt.Println("  go run main.go 3J98t1WpEZ73CNmQviecrnyiWrnqRhWNLy")
	fmt.Println("  go run main.go bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh")
	fmt.Println("")
	fmt.Println("Supported address types:")
	fmt.Println("  - P2PKH (Legacy): starts with 1")
	fmt.Println("  - P2SH (Script): starts with 3")
	fmt.Println("  - P2WPKH/P2WSH (Bech32): starts with bc1")
}

func main() {
	// Check command line arguments
	if len(os.Args) != 2 {
		printUsage()
		os.Exit(1)
	}

	address := os.Args[1]

	// Show startup information
	fmt.Println("Bitcoin Balance Checker v1.0")
	fmt.Println("Fetching balance from multiple APIs...")
	fmt.Println()

	// Get balance information
	balance, err := getBitcoinBalance(address)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		fmt.Println("\nTroubleshooting:")
		fmt.Println("- Check if the address format is correct")
		fmt.Println("- Ensure you have internet connection")
		fmt.Println("- APIs might be temporarily unavailable")
		os.Exit(1)
	}

	// Display the results
	formatBalance(balance)
}
