package modules

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidBroadcastMessageUsesTelegramUTF16Limit(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    bool
	}{
		{name: "empty", message: "", want: false},
		{name: "plain text", message: "NexGuard update", want: true},
		{name: "exact UTF-16 limit", message: strings.Repeat("😀", 2000), want: true},
		{name: "over UTF-16 limit", message: strings.Repeat("😀", 2001), want: false},
		{name: "invalid UTF-8", message: string([]byte{0xff}), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validBroadcastMessage(tt.message); got != tt.want {
				t.Fatalf("validBroadcastMessage() = %v, want %v", got, tt.want)
			}
		})
	}
}


func TestBroadcastRetryDelayOnlyRetriesTelegramRateLimits(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		wantDelay time.Duration
		wantRetry bool
	}{
		{name: "retry after", err: errors.New("Too Many Requests: retry after 5"), wantDelay: 5 * time.Second, wantRetry: true},
		{name: "rate limit without delay", err: errors.New("429 Too Many Requests"), wantDelay: time.Second, wantRetry: true},
		{name: "long retry deadline is not shortened", err: errors.New("Too Many Requests: retry after 60"), wantRetry: false},
		{name: "network error is not retried", err: errors.New("connection reset by peer"), wantRetry: false},
		{name: "nil error", err: nil, wantRetry: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDelay, gotRetry := broadcastRetryDelay(tt.err)
			if gotDelay != tt.wantDelay || gotRetry != tt.wantRetry {
				t.Fatalf("broadcastRetryDelay(%v) = %s/%t, want %s/%t", tt.err, gotDelay, gotRetry, tt.wantDelay, tt.wantRetry)
			}
		})
	}
}

func TestRetryBroadcastSendRetriesOnlyRateLimits(t *testing.T) {
	t.Run("rate limit then success", func(t *testing.T) {
		calls := 0
		var waits []time.Duration
		err := retryBroadcastSend(func() error {
			calls++
			if calls == 1 {
				return errors.New("Too Many Requests: retry after 2")
			}
			return nil
		}, func(delay time.Duration) { waits = append(waits, delay) }, broadcastRetryDelay)
		if err != nil {
			t.Fatalf("retryBroadcastSend() error = %v", err)
		}
		if calls != 2 || len(waits) != 1 || waits[0] != 2*time.Second {
			t.Fatalf("calls/waits = %d/%v, want 2 calls and one 2s wait", calls, waits)
		}
	})

	t.Run("network error is one attempt", func(t *testing.T) {
		calls := 0
		waits := 0
		wantErr := errors.New("connection reset")
		gotErr := retryBroadcastSend(func() error {
			calls++
			return wantErr
		}, func(time.Duration) { waits++ }, broadcastRetryDelay)
		if !errors.Is(gotErr, wantErr) || calls != 1 || waits != 0 {
			t.Fatalf("error/calls/waits = %v/%d/%d, want original error/1/0", gotErr, calls, waits)
		}
	})

	t.Run("rate limit stops after configured retries", func(t *testing.T) {
		calls := 0
		waits := 0
		wantErr := errors.New("Too Many Requests: retry after 1")
		gotErr := retryBroadcastSend(func() error {
			calls++
			return wantErr
		}, func(time.Duration) { waits++ }, broadcastRetryDelay)
		if !errors.Is(gotErr, wantErr) || calls != broadcastMaxRetries+1 || waits != broadcastMaxRetries {
			t.Fatalf("error/calls/waits = %v/%d/%d, want original error/%d/%d", gotErr, calls, waits, broadcastMaxRetries+1, broadcastMaxRetries)
		}
	})
}

func TestShouldSendBroadcastProgress(t *testing.T) {
	for _, tt := range []struct {
		processed int
		total     int
		want      bool
	}{
		{processed: 0, total: 25, want: false},
		{processed: 9, total: 25, want: false},
		{processed: 10, total: 25, want: true},
		{processed: 20, total: 25, want: true},
		{processed: 20, total: 20, want: false},
		{processed: 30, total: 25, want: false},
	} {
		if got := shouldSendBroadcastProgress(tt.processed, tt.total); got != tt.want {
			t.Fatalf("shouldSendBroadcastProgress(%d, %d) = %t, want %t", tt.processed, tt.total, got, tt.want)
		}
	}
}
