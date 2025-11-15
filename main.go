package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
)

type PlayerDBResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Player struct {
			Username string `json:"username"`
			ID       string `json:"id"`
			RawID    string `json:"raw_id"`
		} `json:"player"`
	} `json:"data"`
	Success bool `json:"success"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <gamertag>\n", os.Args[0])
		os.Exit(1)
	}

	gamertag := os.Args[1]

	// Call PlayerDB API
	url := fmt.Sprintf("https://playerdb.co/api/player/xbox/%s", gamertag)
	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching data: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "API returned status code: %d\n", resp.StatusCode)
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading response: %v\n", err)
		os.Exit(1)
	}

	var result PlayerDBResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	if !result.Success {
		fmt.Fprintf(os.Stderr, "API error: %s\n", result.Message)
		os.Exit(1)
	}

	// Get XUID from raw_id
	xuid := result.Data.Player.RawID
	if xuid == "" {
		xuid = result.Data.Player.ID
	}

	// Parse XUID as decimal number
	xuidDec, err := strconv.ParseUint(xuid, 10, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing XUID: %v\n", err)
		os.Exit(1)
	}

	// Output results
	fmt.Printf("Gamertag: %s\n", result.Data.Player.Username)
	fmt.Printf("XUID (hex): %X\n", xuidDec)
	fmt.Printf("XUID (dec): %d\n", xuidDec)
}
