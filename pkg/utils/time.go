package utils

import "time"

func Current7Days() time.Time {
	now := time.Now()
	return now.AddDate(0, 0, -7)
}
func Current3Days() time.Time {
	now := time.Now()
	return now.AddDate(0, 0, -3)
}
func CurrentNDays(n int) time.Time {
	now := time.Now()
	return now.AddDate(0, 0, -n)
}
