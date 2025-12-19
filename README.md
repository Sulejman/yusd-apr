# YUSD APR Tracker

Tracks daily and weekly APR of the Aegis YUSD staking vault.

## Installation

**Prerequisites:**
- Go 1.25
- Ethereum RPC endpoint with archive capability

**Setup:**

```bash
# Clone the repository
git clone git@github.com:Sulejman/yusd-apr.git
cd yusd-apr

# Configure environment
cp .env.example .env
# Edit .env and set your RPC_URL

# Install dependencies
go mod download
```

## Usage

Simply run the tracker - it automatically detects what data you have and fills in missing dates:

```bash
go run cmd/tracker/main.go
```

**What it does:**
- Checks existing data in `data/apr_history.json`
- If empty: fills from `START_DATE` (default: 2025-06-01) to today
- If there is existing data: fills only missing dates from last recorded date to today


## How It Works

**Share Price Method:**
- Uses ERC-4626 `convertToAssets(1e18)` to get share price
- Share price only changes with yield (not deposits/withdrawals)
- Accurately tracks vault performance

**APR Formula:**
```
Period Return = (Current Price - Previous Price) / Previous Price × 100
APR = (Period Return / Days) × 365
```
