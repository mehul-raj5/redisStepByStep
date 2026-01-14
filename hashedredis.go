package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

type Store struct {
	Data    map[string]map[string]string
	expires map[string]int64
}

var redisNil = fmt.Errorf("redis: nil")
var redis Store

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

func handlecommand(ctxCan context.Context, line string) (string, error) {
	ctxTime, cancel := context.WithTimeout(ctxCan, 2*time.Second)
	defer cancel()

	select {
	case <-ctxTime.Done():
		return "", ctxTime.Err()
	default:
		line = strings.TrimSpace(line)
		parts := strings.Fields(line)
		if len(parts) == 0 {
			return "", fmt.Errorf("empty command")
		}

		cmd := strings.ToUpper(parts[0])

		switch cmd {

		case "HGET":
			if len(parts) != 3 {
				return "", fmt.Errorf("ERR wrong number of arguments for HGET")
			}
			val, err := redis.HGet(parts[1], parts[2])
			if err != nil {
				return "nil", nil
			}
			return val, nil

		case "HSET":
			if len(parts) < 4 {
				return "", fmt.Errorf("ERR wrong number of arguments for HSET")
			}
			n, err := redis.HSet(parts[1], toAny(parts[2:])...)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("%d", n), nil

		case "EXPIRE":
			if len(parts) != 3 {
				return "", fmt.Errorf("ERR wrong number of arguments for EXPIRE")
			}
			ttl, err := time.ParseDuration(parts[2] + "ms")
			if err != nil {
				return "", fmt.Errorf("ERR invalid ttl")
			}
			ok := redis.Expires(parts[1], ttl.Milliseconds())
			if ok {
				return "1", nil
			}
			return "0", nil

		default:
			return "", fmt.Errorf("ERR unknown command")
		}
	}
}

func toAny(s []string) []any {
	res := make([]any, len(s))
	for i, v := range s {
		res[i] = v
	}
	return res
}

func handleconn(ctx context.Context, conn net.Conn) {
	defer conn.Close()

	ctxCan, cancel := context.WithCancel(ctx)
	defer cancel()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	for {
		select {
		case <-ctxCan.Done():
			return
		default:
			line, err := reader.ReadString('\n')
			if err != nil {
				cancel()
				return
			}

			resp, err := handlecommand(ctxCan, line)
			if err != nil {
				writer.WriteString(err.Error() + "\n")
			} else {
				writer.WriteString(resp + "\n")
			}
			writer.Flush()
		}
	}
}

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	fmt.Println("Redis like server running on :8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleconn(ctx, conn)
	}
}
