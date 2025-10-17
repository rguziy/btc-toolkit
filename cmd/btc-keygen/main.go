package main

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"time"

	// NOTE:
	// This package is marked deprecated in Go because RIPEMD-160 is considered
	// a legacy hash and should not be used in new protocols.
	// However, Bitcoin addresses *require* HASH160 = RIPEMD160(SHA256(pubKey)).
	// Therefore, we must use this implementation for compatibility.
	"golang.org/x/crypto/ripemd160"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcutil/base58"
)

// checksum calculates the double-SHA256 checksum used in Base58Check
func checksum(input []byte) []byte {
	hash1 := sha256.Sum256(input)
	hash2 := sha256.Sum256(hash1[:])
	return hash2[:4]
}

// saveWalletToFileLegacy writes wallet data into a timestamped file under wallets/
func saveWalletToFileLegacy(content string) {
	// format timestamp
	timestamp := time.Now().Format("2006-01-02_15-04-05")
	filename := fmt.Sprintf("wallet_%s.txt", timestamp)

	// ensure wallets/ directory exists
	if _, err := os.Stat("wallets"); os.IsNotExist(err) {
		if err := os.Mkdir("wallets", 0700); err != nil {
			log.Fatalf("Failed to create wallets directory: %v", err)
		}
	}

	// build full path
	fullPath := fmt.Sprintf("wallets/%s", filename)

	file, err := os.Create(fullPath)
	if err != nil {
		log.Fatalf("Failed to create wallet file: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		log.Fatalf("Failed to write wallet file: %v", err)
	}

	fmt.Printf("Wallet successfully saved to: %s\n", fullPath)
}

// generateBitcoinWalletLegacy creates a Legacy Bitcoin wallet (P2PKH, uncompressed)
func generateBitcoinWalletLegacy() {
	// 1. Generate private key on secp256k1 curve
	priv, err := ecdsa.GenerateKey(btcec.S256(), rand.Reader)
	if err != nil {
		log.Fatalf("Failed to generate private key: %v", err)
	}
	privBytes := priv.D.Bytes()

	// 2. Build WIF (0x80 prefix, no compression flag, Base58Check)
	versioned := append([]byte{0x80}, privBytes...)
	wif := base58.Encode(append(versioned, checksum(versioned)...))

	// 3. Build uncompressed public key (0x04 || X || Y)
	pubKey := append([]byte{0x04}, append(priv.X.Bytes(), priv.Y.Bytes()...)...)

	// 4. HASH160(pubKey) = RIPEMD160(SHA256(pubKey))
	sha := sha256.Sum256(pubKey)
	rip := ripemd160.New() // must use RIPEMD-160 for Bitcoin compatibility
	rip.Write(sha[:])
	pubKeyHash := rip.Sum(nil)

	// 5. Add version prefix 0x00 (mainnet) and Base58Check encode
	versionedHash := append([]byte{0x00}, pubKeyHash...)
	address := base58.Encode(append(versionedHash, checksum(versionedHash)...))

	// 6. Prepare output text
	output := fmt.Sprintf(
		"Bitcoin Wallet Generated on %s\n"+
			"========================================\n\n"+
			"PRIVATE KEY INFORMATION:\n"+
			"Private Key (Hex): %s\n\n"+
			"PRIVATE KEY (WIF - Legacy): %s\n"+
			"Bitcoin Address (Legacy P2PKH): %s\n\n"+
			"USAGE:\n"+
			"- Import the WIF into Electrum, Bitcoin Core or other wallets\n"+
			"- This format is legacy-compatible and widely supported\n\n"+
			"TECHNICAL DETAILS:\n"+
			"Curve: secp256k1\n"+
			"Public Key (uncompressed): %s\n"+
			"Address Type: Legacy P2PKH (starts with '1')\n"+
			"Network: Bitcoin Mainnet\n\n"+
			"SECURITY NOTES:\n"+
			"- Keep the private key secret!\n"+
			"- Anyone with the WIF can spend the funds.\n"+
			"- Backup this file in secure locations.\n"+
			"- Never share the private key.\n",
		time.Now().Format("2006-01-02 15:04:05"),
		hex.EncodeToString(privBytes),
		wif,
		address,
		hex.EncodeToString(pubKey),
	)

	// 7. Print to stdout and save into file
	fmt.Println(output)
	saveWalletToFileLegacy(output)
}

func main() {
	generateBitcoinWalletLegacy()
}
