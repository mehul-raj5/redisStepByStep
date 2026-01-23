package main

import (
	"bufio"
	"context"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type replayCtxKey struct{}

var (
	cmdHistoryOnce sync.Once
	cmdHistoryCh   chan []string
)

// startCmdHistoryWriter opens CMDHISTORY.txt once and starts a single goroutine
// that serializes all writes coming in through cmdHistoryCh.
func startCmdHistoryWriter() {
	cmdHistoryOnce.Do(func() {
		cmdHistoryCh = make(chan []string, 1024)

		f, err := os.OpenFile("CMDHISTORY.txt", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			// If we can't open the file, disable persistence but keep server running.
			close(cmdHistoryCh)
			cmdHistoryCh = nil
			return
		}

		w := bufio.NewWriter(f)
		var mu sync.Mutex

		go func() {
			defer func() {
				_ = w.Flush()
				_ = f.Close()
			}()

			for args := range cmdHistoryCh {
				if len(args) == 0 {
					continue
				}
				line := strings.Join(args, " ")
				mu.Lock()
				_, _ = io.WriteString(w, line+"\n")
				_ = w.Flush()
				mu.Unlock()
			}
		}()
	})
}

func enqueueCmdHistory(args []string) {
	if cmdHistoryCh == nil {
		return
	}
	
	// Convert EXPIRE to EXPIREAT (absolute time) before storing
	cmd := strings.ToLower(args[0])
	if cmd == "expire" && len(args) == 3 {
		// Parse the TTL in milliseconds
		ttlMs, err := strconv.ParseInt(args[2], 10, 64)
		if err == nil {
			// Convert to absolute expiry time
			expireAt := time.Now().UnixMilli() + ttlMs
			// Replace EXPIRE with EXPIREAT
			args = []string{"EXPIREAT", args[1], strconv.FormatInt(expireAt, 10)}
		}
	}
	
	// Buffered channel to avoid blocking hot path; drop if full.
	select {
	case cmdHistoryCh <- args:
	default:
	}
}

// handleExpireAtReplay processes EXPIREAT commands during replay.
// It checks if the key exists and if it's expired:
// - If expired: deletes the key from the database
// - If not expired: updates the expiry time
func handleExpireAtReplay(key string, expireAtMs int64) {
	now := time.Now().UnixMilli()
	
	// Check if key exists in database
	if !redis.KeyExists(key) {
		return // Key doesn't exist, nothing to do
	}
	
	if expireAtMs <= now {
		// Key has expired, delete it
		redis.DeleteKey(key)
	} else {
		// Key not expired, update the expiry time
		ttlMs := expireAtMs - now
		redis.Expires(key, ttlMs)
	}
}

// loadcmd replays commands from CMDHISTORY.txt (one command per line).
// If the file doesn't exist, it returns without doing anything.
func loadcmd() {
	f, err := os.Open("CMDHISTORY.txt")
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		return
	}
	defer f.Close()

	// Mark this context as "replay" so handleCommand doesn't re-log commands.
	ctx := context.WithValue(context.Background(), replayCtxKey{}, true)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}
		
		// Handle EXPIREAT specially during replay
		cmd := strings.ToUpper(args[0])
		if cmd == "EXPIREAT" && len(args) == 3 {
			expireAtMs, err := strconv.ParseInt(args[2], 10, 64)
			if err == nil {
				handleExpireAtReplay(args[1], expireAtMs)
				continue // Skip normal command handling for EXPIREAT during replay
			}
		}
		
		_, _ = handleCommand(ctx, args)
	}

	_ = sc.Err() // ignore scan errors for now
}

