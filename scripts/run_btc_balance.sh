#!/bin/bash
# Checks BTC balances for a given address

ADDRESS="1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"
BIN="../build/btc-balance"

[ -f "$BIN" ] && "$BIN" "$ADDRESS" || echo "❌ Missing binary: $BIN"

