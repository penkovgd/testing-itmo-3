package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const address = "http://localhost:28080"

var client = http.Client{
	Timeout: 10 * time.Minute,
}

type PingResponse struct {
	Replies map[string]string `json:"replies"`
}

func TestPing(t *testing.T) {
	resp, err := client.Get(address + "/api/ping")
	require.NoError(t, err, "cannot ping")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "wrong status")

	var reply PingResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&reply))
	require.Equal(t, "ok", reply.Replies["words"], "no words running")
	require.Equal(t, "ok", reply.Replies["update"], "no db running")
	require.Equal(t, "ok", reply.Replies["search"], "no search running")
}

type Comics struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

type ComicsReply struct {
	Comics []Comics `json:"comics"`
	Total  int      `json:"total"`
}

// login, clean db, check stats (must be zeros)
func prepare(t *testing.T) {
	req, err := http.NewRequest(http.MethodDelete, address+"/api/db", nil)
	require.NoError(t, err, "cannot make request")
	token := login(t)
	req.Header.Add("Authorization", "Token "+token)
	resp, err := client.Do(req)
	require.NoError(t, err, "could not send clean up command")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	updateStats := stats(t)
	require.Equal(t, 0, updateStats.ComicsFetched)
	require.True(t, updateStats.ComicsTotal > 3000, "there are more than 3000 comics in XKCD")
	require.Equal(t, 0, updateStats.WordsTotal)
	require.Equal(t, 0, updateStats.WordsUnique)
	updateStatus, err := status()
	require.Equal(t, "idle", updateStatus, err)
}

func login(t *testing.T) string {
	data := bytes.NewBufferString(`{"name":"admin", "password":"password"}`)
	req, err := http.NewRequest(http.MethodPost, address+"/api/login", data)
	require.NoError(t, err, "cannot make request")
	resp, err := client.Do(req)
	require.NoError(t, err, "could not send login command")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	token, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return string(token)
}

func update(token string) (int, error) {
	req, err := http.NewRequest(http.MethodPost, address+"/api/db/update", nil)
	if err != nil {
		return 0, err
	}
	req.Header.Add("Authorization", "Token "+token)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

type UpdateStats struct {
	WordsTotal    int `json:"words_total"`
	WordsUnique   int `json:"words_unique"`
	ComicsFetched int `json:"comics_fetched"`
	ComicsTotal   int `json:"comics_total"`
}

type UpdateStatus struct {
	Status string `json:"status"`
}

func status() (string, error) {
	resp, err := client.Get(address + "/api/db/status")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if http.StatusOK != resp.StatusCode {
		return "", fmt.Errorf("http status: %v", resp.Status)
	}
	var status UpdateStatus
	if err = json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return "", fmt.Errorf("could not decode: %v", err)
	}
	return status.Status, nil
}

func stats(t *testing.T) UpdateStats {
	resp, err := client.Get(address + "/api/db/stats")
	require.NoError(t, err, "could not get stats")
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var stats UpdateStats
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&stats), "cannot decode")
	return stats
}
