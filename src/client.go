package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
)

type HiScore struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

func ReadHiScores() []HiScore {
	response, err := http.Get("http://localhost:8080")
	if err != nil {
		fmt.Println(err.Error())
		return nil
	}
	defer response.Body.Close()

	responseData, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println(err)
		return nil
	}

	var responseObject []HiScore
	json.Unmarshal(responseData, &responseObject)
	sort.Slice(responseObject, func(i, j int) bool {
		return responseObject[i].Score > responseObject[j].Score
	})
	return responseObject
}

func SubmitNewHiScore(name string, score int) {
	hs := HiScore{name, score}
	leaderboards := ReadHiScores()
	if len(leaderboards) > 9 {
		if leaderboards[9].Score > hs.Score {
			fmt.Println("You didn't make it to the hi-scores.")
			return
		}
	}
	data, _ := json.Marshal(hs)
	response, err := http.Post("http://localhost:8080", "application/json; charset=UTF-8", bytes.NewBuffer(data))
	if err != nil {
		fmt.Println(err)
		return
	}
	response.Body.Close()
}
