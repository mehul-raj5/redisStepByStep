package main

import (
	"fmt"
	"sync"
	"time"
)

// add mutex
type Store struct {
	mu      sync.Mutex
	Data    map[string]map[string]string
	expires map[string]int64
}

var redisNil = fmt.Errorf("redis: nil")
var redis Store

func (redis *Store) HSet(key string, fields ...any) (int, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()
	if len(fields)%2 != 0 {
		return 0, fmt.Errorf("HSET requires even number of arguments")
	}

	redis.expired(key)

	if redis.Data == nil {
		redis.Data = make(map[string]map[string]string)
	}

	if _, exists := redis.Data[key]; !exists {
		redis.Data[key] = make(map[string]string)
	}

	for i := 0; i < len(fields); i += 2 {
		field := fmt.Sprint(fields[i])
		value := fmt.Sprint(fields[i+1])
		redis.Data[key][field] = value
	}
	return len(fields) / 2, nil
}

func (redis *Store) HGet(key string, field string) (string, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()
	if redis.expired(key) {
		return "", redisNil
	}
	val, exists := redis.Data[key][field]
	if !exists {
		return "", redisNil
	}
	return val, nil
}

func (redis *Store) Expires(key string, ttl int64) bool {
	redis.mu.Lock()
	defer redis.mu.Unlock()
	if redis.expired(key) {
		return false
	}
	if _, exists := redis.Data[key]; !exists {
		return false
	}
	if redis.expires == nil {
		redis.expires = make(map[string]int64)
	}
	redis.expires[key] = time.Now().UnixMilli() + ttl
	return true
}

func (redis *Store) expired(key string) bool {
	if redis.expires == nil {
		redis.expires = make(map[string]int64)
	}
	expiry, exists := redis.expires[key]
	if !exists {
		return false
	}
	if time.Now().UnixMilli() >= expiry {
		delete(redis.expires, key)
		delete(redis.Data, key)
		return true
	}
	return false
}

// KeyExists checks if a key exists in the database (after checking expiry)
func (redis *Store) KeyExists(key string) bool {
	redis.mu.Lock()
	defer redis.mu.Unlock()
	
	// Check if expired first
	if redis.expired(key) {
		return false
	}
	
	_, exists := redis.Data[key]
	return exists
}

// DeleteKey deletes a key from the database
func (redis *Store) DeleteKey(key string) {
	redis.mu.Lock()
	defer redis.mu.Unlock()
	
	delete(redis.Data, key)
	delete(redis.expires, key)
}

func toAny(s []string) []any {
	res := make([]any, len(s))
	for i, v := range s {
		res[i] = v
	}
	return res
}
