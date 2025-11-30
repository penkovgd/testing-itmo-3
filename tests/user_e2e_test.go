package api_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserPath_E2E(t *testing.T) {
	prepare(t)
	token := login(t)
	_, err := update(token)
	require.NoError(t, err, "could not update database")

	// Test regular search
	t.Run("regular_search", func(t *testing.T) {
		resp, err := client.Get(address + "/api/search?phrase=" + url.QueryEscape("christmas"))
		require.NoError(t, err, "failed to search")
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var comics ComicsReply
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&comics), "decode failed")

		found := false
		for _, comic := range comics.Comics {
			if comic.ID == 2246 && comic.URL == "https://imgs.xkcd.com/comics/christmas_presents.png" {
				found = true
				break
			}
		}
		require.True(t, found, "comic not found in regular search")
	})

	// Test index search
	t.Run("index_search", func(t *testing.T) {
		resp, err := client.Get(address + "/api/isearch?phrase=" + url.QueryEscape("christmas"))
		require.NoError(t, err, "failed to index search")
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)

		var comics ComicsReply
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&comics), "decode failed")

		found := false
		for _, comic := range comics.Comics {
			if comic.ID == 2246 && comic.URL == "https://imgs.xkcd.com/comics/christmas_presents.png" {
				found = true
				break
			}
		}
		require.True(t, found, "comic not found in index search")
	})
}
