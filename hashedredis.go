package main

import (
	"fmt"
	"time"
)

type Store struct {
	Data    map[string]map[string]string
	expires map[string]int64
	//key -> value
}

// TTL / PTTL

// HMGET / HGETALL

// background expiry goroutine

// SET / GET / MSET

// sync.RWMutex for concurrency
var redisNil = fmt.Errorf("redis: nil")

func (redis *Store) HSet(key string, fields ...any) (int, error) {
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
	_, exists := redis.Data[key]
	if redis.expired(key) {
		return "", redisNil
	}
	val, exists := redis.Data[key][field]
	if !exists {
		return "", redisNil
	}

	//safe to get
	return val, nil
}

func (redis *Store) Expires(key string, ttl int64) bool {
	if redis.expired(key) {
		return false
	}
	if _, exists := redis.Data[key]; !exists {
		return false
	}
	redis.expires[key] = time.Now().UnixMilli() + ttl
	return true
}

func (redis *Store) expired(key string) bool {
	if redis.expires == nil {
		redis.expires = make(map[string]int64)
	}
	if _, exists := redis.expires[key]; !exists {
		return false
	}

	expirytime := redis.expires[key]
	if expirytime > 0 && time.Now().UnixMilli() >= expirytime {
		delete(redis.expires, key)
		delete(redis.Data, key)
		return true
	}
	return false
}
