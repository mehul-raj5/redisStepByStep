package main

import (
	"fmt"
	"sync"
	"time"
)

type Node struct {
	val  string
	next *Node
	prev *Node
}

type pair struct {
	head   *Node
	tail   *Node
	length int
}

type Store struct {
	mu         sync.Mutex
	Data       map[string]map[string]string
	ListData   map[string]pair
	SimpleData map[string]string
	expires    map[string]int64
}

var redisNil = fmt.Errorf("redis: nil")
var redis Store

func (redis *Store) LPush(key string, value string) (int, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	if redis.ListData == nil {
		redis.ListData = make(map[string]pair)
	}

	p := redis.ListData[key]
	if p.head == nil {
		first := &Node{val: value}
		p.head = first
		p.tail = first
		p.length = 1
		redis.ListData[key] = p
		return 1, nil
	}

	newNode := &Node{
		val:  value,
		next: p.head,
	}
	p.head.prev = newNode
	p.head = newNode
	p.length++
	redis.ListData[key] = p
	return p.length, nil
}

func (redis *Store) RPush(key string, value string) (int, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	if redis.ListData == nil {
		redis.ListData = make(map[string]pair)
	}

	p := redis.ListData[key]
	if p.tail == nil {
		first := &Node{val: value}
		p.head = first
		p.tail = first
		p.length = 1
		redis.ListData[key] = p
		return 1, nil
	}

	newNode := &Node{
		val:  value,
		prev: p.tail,
	}
	p.tail.next = newNode
	p.tail = newNode
	p.length++
	redis.ListData[key] = p
	return p.length, nil
}

func (redis *Store) LPop(key string, count int) ([]string, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	p := redis.ListData[key]
	n := p.length
	if n < count {
		return nil, fmt.Errorf("Number of available Items are less than requested")
	}

	arr := make([]string, 0, count)
	curr := p.head
	for i := 0; i < count; i++ {
		arr = append(arr, curr.val)
		curr = curr.next
	}
	if curr == nil {
		p.head = nil
		p.tail = nil
		p.length = 0
	} else {
		curr.prev = nil
		p.head = curr
		p.length -= count
	}
	redis.ListData[key] = p
	return arr, nil
}

func (redis *Store) RPop(key string, count int) ([]string, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	p := redis.ListData[key]
	n := p.length
	if n < count {
		return nil, fmt.Errorf("Number of available Items are less than requested")
	}

	arr := make([]string, 0, count)
	curr := p.tail
	for i := 0; i < count; i++ {
		arr = append(arr, curr.val)
		curr = curr.prev
	}
	if curr == nil {
		p.head = nil
		p.tail = nil
		p.length = 0
	} else {
		curr.next = nil
		p.tail = curr
		p.length -= count
	}
	redis.ListData[key] = p
	return arr, nil
}
func (redis *Store) Set(key string, value string) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	redis.expired(key)

	if redis.SimpleData == nil {
		redis.SimpleData = make(map[string]string)
	}
	redis.SimpleData[key] = value
}

func (redis *Store) Get(key string) (string, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	if redis.expired(key) {
		return "", redisNil
	}

	val, exists := redis.SimpleData[key]
	if !exists {
		return "", redisNil
	}
	return val, nil
}

func (redis *Store) HGetAll(key string) (map[string]string, error) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	if redis.expired(key) {
		return nil, redisNil
	}

	val, exists := redis.Data[key]
	if !exists {
		return nil, redisNil
	}
	return val, nil
}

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
		delete(redis.SimpleData, key)
		delete(redis.ListData, key)
		return true
	}
	return false
}

func (redis *Store) KeyExists(key string) bool {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	if redis.expired(key) {
		return false
	}

	_, existsData := redis.Data[key]
	_, existsSimple := redis.SimpleData[key]
	return existsData || existsSimple
}

func (redis *Store) DeleteKey(key string) {
	redis.mu.Lock()
	defer redis.mu.Unlock()

	delete(redis.Data, key)
	delete(redis.SimpleData, key)
	delete(redis.ListData, key)
	delete(redis.expires, key)
}

func toAny(s []string) []any {
	res := make([]any, len(s))
	for i, v := range s {
		res[i] = v
	}
	return res
}
