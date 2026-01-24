package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func handleCommand(ctxCan context.Context, args []string) (string, error) {
	// Persist the command (but don't re-persist during history replay).
	if ctxCan.Value(replayCtxKey{}) != true {
		enqueueCmdHistory(args)
	}

	ctxTime, cancel := context.WithTimeout(ctxCan, 2*time.Second)
	defer cancel()

	select {
	case <-ctxTime.Done():
		return "", ctxTime.Err()
	default:

		cmd := args[0]
		cmd = strings.ToLower(cmd)
		switch cmd {
		case "ping":
			return "+PONG\r\n", nil
		case "set":
			if len(args) != 3 {
				return "", fmt.Errorf("ERR wrong number of arguments for SET")
			}
			redis.Set(args[1], args[2])
			return "+OK\r\n", nil

		case "get":
			if len(args) != 2 {
				return "", fmt.Errorf("ERR wrong number of arguments for GET")
			}
			val, err := redis.Get(args[1])
			if err != nil {
				return "$-1\r\n", nil
			}
			return fmt.Sprintf("$%d\r\n%s\r\n", len(val), val), nil

		case "hgetall":
			if len(args) != 2 {
				return "", fmt.Errorf("ERR wrong number of arguments for HGETALL")
			}
			res, err := redis.HGetAll(args[1])
			if err != nil {
				return "*0\r\n", nil
			}
			var builder strings.Builder
			builder.WriteString(fmt.Sprintf("*%d\r\n", len(res)*2))
			for k, v := range res {
				builder.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(k), k))
				builder.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
			}
			return builder.String(), nil

		case "hget":
			if len(args) != 3 {
				return "", fmt.Errorf("ERR wrong number of arguments for HGET")
			}
			val, err := redis.HGet(args[1], args[2])
			if err != nil {
				return "$-1\r\n", nil
			}
			return fmt.Sprintf("$%d\r\n%s\r\n", len(val), val), nil

		case "hset":
			if len(args) < 4 {
				return "", fmt.Errorf("ERR wrong number of arguments for HSET")
			}
			n, err := redis.HSet(args[1], toAny(args[2:])...)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf(":%d\r\n", n), nil

		case "expire":
			if len(args) != 3 {
				return "", fmt.Errorf("ERR wrong number of arguments for EXPIRE")
			}
			ttl, err := time.ParseDuration(args[2] + "ms")
			if err != nil {
				return "-ERR invalid ttl\r\n", nil
			}
			ok := redis.Expires(args[1], ttl.Milliseconds())
			if ok {
				return ":1\r\n", nil
			}
			return ":0\r\n", nil

		default:
			return "", fmt.Errorf("ERR unknown command")
		}
	}
}
