package main

import (
	"fmt"
	"time"
)

func main() {

	store := &Store{}

	fmt.Println("==== HSET TEST ====")
	n, err := store.HSet("user:1", "name", "Mehul", "age", "21")
	fmt.Println("Fields added:", n, "Error:", err)

	fmt.Println("\n==== HGET TEST ====")
	val, err := store.HGet("user:1", "name")
	fmt.Println("HGet name:", val, "Error:", err)

	val, err = store.HGet("user:1", "email")
	fmt.Println("HGet email (missing):", val, "Error == redisNil?", err == redisNil)

	fmt.Println("\n==== EXPIRE TEST ====")
	ok := store.Expires("user:1", 2000) // 2 seconds
	fmt.Println("Expire set:", ok)

	fmt.Println("\n==== BEFORE EXPIRY ====")
	val, err = store.HGet("user:1", "age")
	fmt.Println("HGet age:", val, "Error:", err)

	fmt.Println("\nSleeping 3 seconds...")
	time.Sleep(3 * time.Second)

	fmt.Println("\n==== AFTER EXPIRY ====")
	val, err = store.HGet("user:1", "name")
	fmt.Println("HGet name after expiry:", val, "Error == redisNil?", err == redisNil)

	fmt.Println("\n==== RECREATE KEY AFTER EXPIRY ====")
	n, err = store.HSet("user:1", "country", "India")
	fmt.Println("Fields added:", n, "Error:", err)

	val, err = store.HGet("user:1", "country")
	fmt.Println("HGet country:", val, "Error:", err)

	fmt.Println("\n==== EXPIRE NON-EXISTENT KEY ====")
	ok = store.Expires("missing", 1000)
	fmt.Println("Expire missing key:", ok)

	fmt.Println("\n==== DONE ====")

	// var KVredis Store
	// KVredis.Data = make(map[string]string)
	// value, err := KVredis.get("hello")
	// if !err {
	// 	fmt.Printf("key does not exist in the database\n")
	// } else {
	// 	fmt.Printf(value)
	// }

	// KVredis.set("hello", "my name is mehul")

	// value, err = KVredis.get("hello")
	// if !err {
	// 	fmt.Printf("key does not exist in the database\n")
	// } else {
	// 	fmt.Printf("key does exists in the database\n")
	// }

	// err = KVredis.exists("hello")
	// if !err {
	// 	fmt.Printf("key does not exist in the database\n")
	// } else {
	// 	fmt.Printf("hello -> %s\n", value)
	// }

	// err = KVredis.delete("hello")
	// if !err {
	// 	fmt.Printf("key does not exist in the database\n")
	// } else {
	// 	fmt.Printf("delete the key -> value pair successfully\n")
	// }

}
