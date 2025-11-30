package api_test

import (
	"bytes"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAdminPath_E2E(t *testing.T) {
	// Clean database
	prepare(t)

	// Login with wrong credentials
	t.Run("login_with_wrong_credentials", func(t *testing.T) {
		data := bytes.NewBufferString(`{"name":"admin", "password":"wrongpassword"}`)
		req, err := http.NewRequest(http.MethodPost, address+"/api/login", data)
		require.NoError(t, err, "cannot make request")
		resp, err := client.Do(req)
		require.NoError(t, err, "could not send login command")
		defer resp.Body.Close()
		require.Equal(t, http.StatusUnauthorized, resp.StatusCode, "should reject wrong password")
	})

	// Login with correct credentials
	var token string
	t.Run("login_with_correct_credentials", func(t *testing.T) {
		data := bytes.NewBufferString(`{"name":"admin", "password":"password"}`)
		req, err := http.NewRequest(http.MethodPost, address+"/api/login", data)
		require.NoError(t, err, "cannot make request")
		resp, err := client.Do(req)
		require.NoError(t, err, "could not send login command")
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		tokenBytes, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		token = string(tokenBytes)
		require.True(t, len(token) > 0, "token should not be empty")
	})

	// Start parallel updates
	t.Run("parallel_updates", func(t *testing.T) {
		var wg sync.WaitGroup
		var status1, status2 int
		var err1, err2 error

		wg.Add(2)

		// First update
		go func() {
			defer wg.Done()
			status1, err1 = update(token)
		}()

		// Second update - should start shortly after first
		go func() {
			defer wg.Done()
			// Small delay to ensure first update starts
			time.Sleep(100 * time.Millisecond)
			status2, err2 = update(token)
		}()

		wg.Wait()

		require.NoError(t, err1, "error from first update")
		require.NoError(t, err2, "error from second update")

		// One should be OK, one should be Accepted
		require.True(t,
			(status1 == http.StatusOK && status2 == http.StatusAccepted) ||
				(status2 == http.StatusOK && status1 == http.StatusAccepted),
			"wrong statuses from parallel updates, expect OK && Accepted, got %d and %d",
			status1, status2,
		)
	})

	// Wait for update completion and check stats
	t.Run("verify_update_completion_and_stats", func(t *testing.T) {
		updateStatus, err := status()
		require.NoError(t, err, "could not get status")
		require.Equal(t, "idle", updateStatus, "status should be idle after update")

		stats := stats(t)
		require.Equal(t, stats.ComicsTotal, stats.ComicsFetched,
			"total comics should equal fetched comics")
		require.True(t, stats.ComicsTotal > 3000,
			"there should be more than 3000 comics, got %d", stats.ComicsTotal)
	})
}
