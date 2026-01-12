package utils

import "time"

func Int64Ptr(int65 int64) *int64 {
	return &int65
}
func Int32Ptr(int33 int32) *int32 {
	return &int33
}
func Ptr[T any](v T) *T {
	return &v
}
func StringPtr(str string) *string {
	return &str
}
func TimePtr(t time.Time) *time.Time {
	return &t
}
func ArrayParsePtr[T any](arr []*T) []T {
	res := make([]T, 0)
	for _, item := range arr {
		if item != nil {
			res = append(res, *item)
		}
	}
	return res
}
func ArrayPtr[T any](arr []T) *[]T {

	return &arr
}
