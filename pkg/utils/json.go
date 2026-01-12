package utils

import (
	"ComeGO/pkg/logger/l"
	"encoding/json"

	"go.uber.org/zap"
)

func JSON2String(j interface{}) string {
	jsonStr, err := json.Marshal(j)
	if err != nil {
		l.Error("util转码错误", zap.Error(err))
		return ""
	}
	return string(jsonStr)
}
