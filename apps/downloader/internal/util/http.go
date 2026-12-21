package util

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"git.oxl.at/open-bot-list/downloader/internal/config"
)

const maxDownloadRetries = 3

var httpClient = &http.Client{
	Timeout: 60 * time.Second,
}

type httpStatusError struct {
	code int
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("received non-OK HTTP status: %d", e.code)
}

// DownloadFileWithCache fetches a file from a URL and saves it to a local path.
// It is now exported to be used by iplist_downloader.go.
func DownloadFileWithCache(url string, filepath string) error {
	info, err := os.Stat(filepath)
	if err == nil {
		if time.Since(info.ModTime()) < config.MIN_LIST_LIFETIME {
			fmt.Printf("SKIP (fresh < %dh) ", config.MIN_LIST_LIFETIME_HOUR)
			return nil
		}
	}
	return DownloadFile(url, filepath)
}

// DownloadFile fetches a file from a URL and saves it to a local path.
// It retries transient failures (network errors, HTTP 429/5xx) a few times.
func DownloadFile(url string, filepath string) error {
	var lastErr error
	for attempt := 0; attempt < maxDownloadRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}

		if err := downloadFileOnce(url, filepath); err == nil {
			return nil
		} else {
			lastErr = err
			if !isRetryable(err) {
				break
			}
		}
	}
	return lastErr
}

func downloadFileOnce(url string, filepath string) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", config.USER_AGENT_STRING)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &httpStatusError{code: resp.StatusCode}
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func isRetryable(err error) bool {
	var statusErr *httpStatusError
	if errors.As(err, &statusErr) {
		return statusErr.code == http.StatusTooManyRequests || statusErr.code >= 500
	}
	return true
}
