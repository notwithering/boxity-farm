package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

const URL = "https://bloxity.io"

var client = http.Client{}

func newRequestWithContext(context context.Context, method string, path string, body []byte) (*http.Request, error) {
	req, err := http.NewRequestWithContext(context, method, URL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("accept", "*/*")
	req.Header.Set("accept-language", "en-US,en;q=0.8")
	req.Header.Set("cache-control", "no-cache")
	req.Header.Set("pragma", "no-cache")
	req.Header.Set("priority", "u=1, i")
	req.Header.Set("referer", "https://bloxity.io/")
	req.Header.Set("sec-ch-ua", `"Chromium";v="158", "Not.A/Brand";v="24", "Brave";v="158"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-fetch-dest", "empty")
	req.Header.Set("sec-fetch-mode", "cors")
	req.Header.Set("sec-fetch-site", "same-origin")
	req.Header.Set("sec-gpc", "1")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36")

	return req, nil
}

const (
	maxAttempts = 10
)

var limiter = rate.NewLimiter(rate.Every(500*time.Millisecond), 30)

func doWithBackoffWithMonitor(req *http.Request, monitorFn func(*http.Response) bool) (*http.Response, error) {
	ctx := req.Context()
	backoff := time.Second

	for attempt := 1; ; attempt++ {
		if err := limiter.Wait(ctx); err != nil {
			return nil, err
		}

		if attempt > 1 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}

		resp, err := do(req)
		if err == nil {
			return resp, nil
		}

		if monitorFn != nil && monitorFn(resp) {
			return nil, err
		}

		if resp != nil && resp.StatusCode == http.StatusTooManyRequests && attempt < maxAttempts {
			wait := retryAfter(resp, backoff)
			if ctxSleep(ctx, wait) {
				return nil, ctx.Err()
			}
			backoff *= 2
			continue
		}

		return nil, err
	}
}

func doWithBackoff(req *http.Request) (*http.Response, error) {
	return doWithBackoffWithMonitor(req, nil)
}

func ctxSleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return true
	case <-time.After(d):
		return false
	}
}

const maxRetryWait = time.Minute

func retryAfter(resp *http.Response, fallback time.Duration) time.Duration {
	d := fallback/2 + time.Duration(rand.Int63n(int64(fallback/2)))
	if v := resp.Header.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil {
			d = time.Duration(secs) * time.Second
		} else if t, err := http.ParseTime(v); err == nil {
			d = max(time.Until(t), 0)
		}
	}
	return min(d, maxRetryWait)
}

type errorData struct {
	Code    string `json:"code"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

func do(req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return resp, nil
	}

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	if readErr != nil {
		return resp, readErr
	}

	var errData errorData

	if json.Unmarshal(body, &errData) == nil {
		if errData.Code != "" && errData.Error != "" && errData.Message != "" {
			return resp, fmt.Errorf("%s: %s: %s", errData.Code, errData.Error, errData.Message)
		} else if errData.Code != "" && errData.Error != "" {
			return resp, fmt.Errorf("%s: %s", errData.Code, errData.Error)
		} else if errData.Error != "" {
			return resp, errors.New(errData.Error)
		}
	}

	return resp, fmt.Errorf("%d: %s", resp.StatusCode, resp.Status)
}

func parse[T any](resp *http.Response) (T, error) {
	var zero T

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return zero, err
	}

	var data T
	if err := json.Unmarshal(body, &data); err != nil {
		return zero, err
	}

	return data, nil
}
