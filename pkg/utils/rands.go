package utils

import "math/rand"

const (
	RAND_KIND_NUM   = 0 + iota
	RAND_KIND_LOWER // 小写字母
	RAND_KIND_UPPER // 大写字母
	RAND_KIND_ALL   // 数字、大小写字母
)

// Rand 随机字符串
// size 生成的字符串长度
// kind 字符串类型，0:数字，1:小写字母，2:大写字母，3:数字、大小写字母
func Rand(size int, kind int) string {
	iKind, kinds, result := kind, [][]int{{10, 48}, {26, 97}, {26, 65}}, make([]byte, size)
	isAll := kind > 2 || kind < 0
	for i := 0; i < size; i++ {
		if isAll { // random iKind
			iKind = rand.Intn(3)
		}
		scope, base := kinds[iKind][0], kinds[iKind][1]
		result[i] = uint8(base + rand.Intn(scope))
	}
	return string(result)
}
