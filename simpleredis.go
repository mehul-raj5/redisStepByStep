package main

// type Store struct {
// 	Data map[string]string
// 	//key -> value
// }

// // exists, set,get,delete
// func (redis Store) set(key string, value string) bool {
// 	redis.Data[key] = value
// 	return true
// }
// func (redis Store) get(key string) (string, bool) {
// 	_, err := redis.Data[key]
// 	if err != true {
// 		return "Key does not exist", false
// 	}
// 	return redis.Data[key], true
// }
// func (redis Store) exists(key string) bool {
// 	_, err := redis.Data[key]
// 	if err != true {
// 		return false
// 	}
// 	return true
// }
// func (redis Store) delete(key string) bool {
// 	_, err := redis.Data[key]
// 	if err != true {
// 		return false
// 	}
// 	delete(redis.Data, key)
// 	return true
// }
