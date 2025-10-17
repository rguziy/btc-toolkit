# 🛠️ BTC Toolkit

BTC Toolkit is a simple command-line toolkit written in Go for working with Bitcoin.  
It currently includes two utilities:

- **btc-keygen** – Generate Bitcoin legacy wallets (private key + address)  
- **btc-balance** – Check balance and transaction stats for a given Bitcoin address  

---

## 📦 Features

### btc-keygen
- Generates a random private key (hex & WIF formats)
- Produces a corresponding **Legacy (P2PKH)** Bitcoin address
- Saves wallet details into `wallets/` directory with timestamped filenames

### btc-balance
- Validates Bitcoin address format (P2PKH, P2SH, Bech32)
- Fetches balance and transaction info from multiple providers:
  - [Blockstream API](https://blockstream.info/)
  - [Blockchain.info](https://www.blockchain.com/explorer)
- Displays results in BTC and satoshi with detailed statistics
- Provides fallback in case one API is unavailable

---

## 🚀 Installation

Each tool is built as a standalone Go command under `cmd/`. You can build them using `make`:

```bash
make
```

---

## 🧑‍💻 Usage

### Generate Bitcoin address

```bash
./build/btc-keygen
```

Output:
```
Private Key (Hex):   5e8c3f1...
Private Key (WIF):   L1aW4aubDFB7yfras2S1mMEWBx4Gg9M9bZy...
Bitcoin Address:     1FfmbHfnpaZjKFvyi1okTjJJusN455paPH
Wallet saved to: wallets/wallet_2025-09-20_11-51-37.txt
```

### Check Bitcoin address balance
```bash
./build/btc-balance <bitcoin_address>
```

Example:
```bash
./btc-balance 1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa
```

Output:
```
Bitcoin Balance Checker v1.0
Fetching balance from multiple APIs...

==================================================
BITCOIN ADDRESS BALANCE
==================================================
Address: 1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa
Provider: Blockstream
--------------------------------------------------
Balance: 68.12345678 BTC
Balance: 6,812,345,678 satoshi
--------------------------------------------------
Total Received: 100.00000000 BTC (10,000,000,000 satoshi)
Total Sent: 31.87654322 BTC (3,187,654,322 satoshi)
Transaction Count: 512
--------------------------------------------------
Status: ✓ Address has funds
Large Balance: 68.12 BTC
==================================================
```

---

## ⚠️ Disclaimer
This project is for educational purposes only.
Do not use it to store real funds without understanding the risks.
Always keep private keys secure.

---

## 📜 License
This project is licensed under the MIT License.