package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync/atomic"
	"time"
)

type HiScore struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

const maxHiScores = 10
const maxNameLength = 16

// Hiscores are always kept in a local file. The server is optional: when it's
// reachable its leaderboard is shown and new scores are also submitted to it.
// Defaults to the Cloudflare Worker in backend/cloudflare; set
// LIQUIDATOR_HISCORE_URL to use another server, e.g. http://localhost:8080 for
// the Go backend.
var hiscoreServerURL = envOr("LIQUIDATOR_HISCORE_URL", "https://liquidator-hiscores.antero-lindell.workers.dev")
var httpClient = &http.Client{Timeout: 3 * time.Second}

var localHiScores []HiScore
var remoteHiScores atomic.Pointer[[]HiScore] // nil while the server is unreachable
var remoteFetchSeq atomic.Int64              // Discards results of outdated fetches
var lastSubmitted *HiScore                   // Highlighted on the leaderboard

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func hiscoreFilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "liquidator", "hiscores.json")
}

func loadLocalHiScores() {
	data, err := os.ReadFile(hiscoreFilePath())
	if err != nil {
		return // No hiscores saved yet
	}
	var scores []HiScore
	if err := json.Unmarshal(data, &scores); err != nil {
		fmt.Println("hiscores:", err)
		return
	}
	localHiScores = topScores(scores)
}

func saveLocalHiScores() {
	path := hiscoreFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Println("hiscores:", err)
		return
	}
	data, _ := json.MarshalIndent(localHiScores, "", "  ")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fmt.Println("hiscores:", err)
	}
}

// topScores returns a sorted copy of the best maxHiScores scores.
func topScores(scores []HiScore) []HiScore {
	sorted := slices.Clone(scores)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Score > sorted[j].Score
	})
	if len(sorted) > maxHiScores {
		sorted = sorted[:maxHiScores]
	}
	return sorted
}

func makesBoard(board []HiScore, score int) bool {
	return len(board) < maxHiScores || score > board[len(board)-1].Score
}

func qualifiesForHiScores(score int) bool {
	if score <= 0 {
		return false
	}
	if makesBoard(localHiScores, score) {
		return true
	}
	remote := remoteHiScores.Load()
	return remote != nil && makesBoard(*remote, score)
}

// displayedHiScores returns the server's leaderboard when it's available and
// includes the player's new score, and the local one otherwise.
func displayedHiScores() (scores []HiScore, online bool) {
	if remote := remoteHiScores.Load(); remote != nil {
		if lastSubmitted == nil || slices.Contains(*remote, *lastSubmitted) {
			return *remote, true
		}
	}
	return localHiScores, false
}

// fetchRemoteHiScores updates remoteHiScores in the background.
func fetchRemoteHiScores() {
	seq := remoteFetchSeq.Add(1)
	url := hiscoreServerURL
	go func() {
		scores, err := getRemoteHiScores(url)
		if seq != remoteFetchSeq.Load() {
			return // A newer fetch has started
		}
		if err != nil {
			remoteHiScores.Store(nil)
			return
		}
		remoteHiScores.Store(&scores)
	}()
}

func getRemoteHiScores(url string) ([]HiScore, error) {
	response, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hiscore server: %s", response.Status)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	var scores []HiScore
	if err := json.Unmarshal(data, &scores); err != nil {
		return nil, err
	}
	return topScores(scores), nil
}

// submitHiScore saves the score locally right away and sends it to the server
// in the background.
func submitHiScore(entry HiScore) {
	lastSubmitted = &entry
	localHiScores = topScores(append(slices.Clone(localHiScores), entry))
	saveLocalHiScores()

	// Show the new score on the online leaderboard without waiting for the server
	if remote := remoteHiScores.Load(); remote != nil {
		updated := topScores(append(slices.Clone(*remote), entry))
		remoteHiScores.Store(&updated)
	}

	seq := remoteFetchSeq.Add(1)
	url := hiscoreServerURL
	go func() {
		data, _ := json.Marshal(entry)
		response, err := httpClient.Post(url, "application/json; charset=UTF-8", bytes.NewReader(data))
		if err != nil {
			return // Server unreachable; the score is still saved locally
		}
		response.Body.Close()
		if scores, err := getRemoteHiScores(url); err == nil && seq == remoteFetchSeq.Load() {
			remoteHiScores.Store(&scores)
		}
	}()
}
