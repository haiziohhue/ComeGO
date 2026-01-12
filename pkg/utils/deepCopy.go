package utils

import "encoding/json"

func CopyStruct[T any](old T) (new T) {
	marshal, _ := json.Marshal(old)
	var newStruct T
	_ = json.Unmarshal(marshal, &newStruct)
	return newStruct
}
