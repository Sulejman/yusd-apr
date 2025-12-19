package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"yusd-apr/pkg/calculator"
	"yusd-apr/pkg/ethereum"
	"yusd-apr/pkg/storage"

	"github.com/joho/godotenv"
)

const (
	DefaultContract = "0xfe0ccc9942e98c963fe6b4e5194eb6e3baa4cb64"
	DefaultDecimals = 18
)

func main() {
	_ = godotenv.Load()

	rpcURL := os.Getenv("RPC_URL")
	if rpcURL == "" {
		log.Fatal("RPC_URL environment variable required")
	}

	contract := getEnv("CONTRACT", DefaultContract)
	dataFile := getEnv("DATA_FILE", "./data/apr_history.json")
	startDate := getEnvDate("START_DATE", time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC))

	log.Printf("Starting YUSD APR Tracker")
	log.Printf("Contract: %s", contract)
	log.Printf("Data file: %s", dataFile)
	log.Printf("Start date: %s", startDate.Format("2006-01-02"))

	ethClient, err := ethereum.NewClient(rpcURL, contract)
	if err != nil {
		log.Fatalf("Failed to create Ethereum client: %v", err)
	}

	calc := calculator.NewCalculator(DefaultDecimals)
	store := storage.NewStore(dataFile)
	ctx := context.Background()

	if err := updateMissingDates(ctx, ethClient, calc, store, startDate); err != nil {
		log.Fatalf("Update failed: %v", err)
	}
}

func updateMissingDates(ctx context.Context, ethClient *ethereum.Client, calc *calculator.Calculator, store *storage.Store, startDate time.Time) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)

	existingSnapshots, err := store.Load()
	if err != nil {
		log.Printf("No existing data found, starting fresh from %s", startDate.Format("2006-01-02"))
		existingSnapshots = []calculator.Snapshot{}
	}

	var fillFromDate time.Time
	if len(existingSnapshots) == 0 {
		fillFromDate = startDate
		log.Printf("Store is empty, filling from START_DATE: %s to today", startDate.Format("2006-01-02"))
	} else {
		latestDate := existingSnapshots[0].Date
		for _, snap := range existingSnapshots {
			if snap.Date.After(latestDate) {
				latestDate = snap.Date
			}
		}
		fillFromDate = latestDate.AddDate(0, 0, 1)
		log.Printf("Latest recorded date: %s, filling from %s to today", latestDate.Format("2006-01-02"), fillFromDate.Format("2006-01-02"))
	}

	// Check if we're already up to date
	if fillFromDate.After(today) {
		log.Printf("Already up to date! No missing dates to fill.")
		return nil
	}

	// Collect snapshots for missing dates
	var newSnapshots []calculator.Snapshot

	for date := fillFromDate; !date.After(today); date = date.AddDate(0, 0, 1) {
		log.Printf("Processing %s", date.Format("2006-01-02"))

		blockNum, err := getBlockByDate(date)
		if err != nil {
			log.Printf("  Warning: failed to get block: %v", err)
			continue
		}

		// Get share price using convertToAssets method
		sharePrice, err := ethClient.GetSharePrice(ctx, blockNum)
		if err != nil {
			log.Printf("  Warning: failed to get share price: %v", err)
			continue
		}

		snapshot := calculator.Snapshot{
			Date:        date,
			BlockNumber: blockNum,
			SharePrice:  sharePrice,
		}

		newSnapshots = append(newSnapshots, snapshot)
		time.Sleep(200 * time.Millisecond) // Rate limiting
	}

	if len(newSnapshots) == 0 {
		log.Printf("No new snapshots collected")
		return nil
	}

	log.Printf("Collected %d new snapshots, now calculating APRs...", len(newSnapshots))

	// Combine existing and new snapshots for APR calculation
	allSnapshots := append(existingSnapshots, newSnapshots...)

	// Calculate APRs for new snapshots only
	for i := range newSnapshots {
		snapshot := &newSnapshots[i]

		// Daily APR (1 day lookback)
		oneDayAgo := snapshot.Date.AddDate(0, 0, -1)
		if prev := calculator.FindSnapshotByDate(allSnapshots, oneDayAgo); prev != nil {
			periodReturn, apr, days, err := calc.CalculateAPR(snapshot, prev)
			if err == nil {
				snapshot.DailyReturn = &periodReturn
				snapshot.DailyAPR = &apr
				log.Printf("  Daily APR (%.1f days): %.4f%% return → %.2f%% annualized", days, periodReturn, apr)
			}
		}

		// Weekly APR (7 day lookback)
		sevenDaysAgo := snapshot.Date.AddDate(0, 0, -7)
		if prev := calculator.FindSnapshotByDate(allSnapshots, sevenDaysAgo); prev != nil {
			periodReturn, apr, days, err := calc.CalculateAPR(snapshot, prev)
			if err == nil {
				snapshot.WeeklyReturn = &periodReturn
				snapshot.WeeklyAPR = &apr
				log.Printf("  Weekly APR (%.1f days): %.4f%% return → %.2f%% annualized", days, periodReturn, apr)
			}
		}
	}

	// Append new snapshots to store
	for _, snapshot := range newSnapshots {
		if err := store.Append(snapshot); err != nil {
			return fmt.Errorf("failed to save snapshot: %w", err)
		}
	}

	log.Printf("Update complete! Added %d new snapshots", len(newSnapshots))
	return nil
}

// getBlockByDate fetches block number from DefiLlama API
func getBlockByDate(date time.Time) (int64, error) {
	timestamp := date.Unix()
	url := fmt.Sprintf("https://coins.llama.fi/block/ethereum/%d", timestamp)

	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result struct {
		Height int64 `json:"height"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Height, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvDate(key string, defaultValue time.Time) time.Time {
	if value := os.Getenv(key); value != "" {
		if t, err := time.Parse("2006-01-02", value); err == nil {
			return t.UTC()
		}
	}
	return defaultValue
}
