#!/bin/bash
# Generates a new BTC keypair

BIN="../build/btc-keygen"

if [ ! -f "$BIN" ]; then
  echo "❌ Binary not found: $BIN"
  exit 1
fi

"$BIN"

