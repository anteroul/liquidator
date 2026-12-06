package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"
)

func TestLocalHiScoresWithoutServer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	hiscoreServerURL = "http://127.0.0.1:1" // Nothing listens here
	localHiScores, lastSubmitted = nil, nil
	remoteHiScores.Store(nil)

	for i := 1; i <= 12; i++ {
		if !qualifiesForHiScores(i * 100) {
			t.Fatalf("score %d should qualify", i*100)
		}
		submitHiScore(HiScore{Name: "p", Score: i * 100})
	}
	if len(localHiScores) != maxHiScores || localHiScores[0].Score != 1200 || localHiScores[9].Score != 300 {
		t.Fatalf("unexpected board: %+v", localHiScores)
	}
	if qualifiesForHiScores(300) || !qualifiesForHiScores(301) {
		t.Fatal("qualification threshold wrong")
	}

	// Survives a restart
	localHiScores = nil
	loadLocalHiScores()
	if len(localHiScores) != maxHiScores || localHiScores[0].Score != 1200 {
		t.Fatalf("not persisted: %+v", localHiScores)
	}
	if _, online := displayedHiScores(); online {
		t.Fatal("should show local board when server is down")
	}
}

func TestRemoteHiScores(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var mu sync.Mutex
	var server []HiScore
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			var s HiScore
			json.NewDecoder(r.Body).Decode(&s)
			server = append(server, s)
		}
		json.NewEncoder(w).Encode(server)
	}))
	defer ts.Close()
	hiscoreServerURL = ts.URL
	localHiScores, lastSubmitted = nil, nil
	server = []HiScore{{"Joe", 5000}}

	fetchRemoteHiScores()
	waitFor(t, func() bool { return remoteHiScores.Load() != nil })
	submitHiScore(HiScore{Name: "Me", Score: 7000})
	waitFor(t, func() bool { mu.Lock(); defer mu.Unlock(); return len(server) == 2 })
	scores, online := displayedHiScores()
	if !online || scores[0] != (HiScore{"Me", 7000}) {
		t.Fatalf("got %+v online=%v", scores, online)
	}
	if _, err := os.Stat(hiscoreFilePath()); err != nil {
		t.Fatal("score not saved locally:", err)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	for i := 0; i < 100; i++ {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out")
}
