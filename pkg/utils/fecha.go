package utils

import "time"

func GetFechaYYYYMMDDHHmm() string {
	t := time.Now().Format("2006/01/02 15:04")
	return t
}

func GetFechaYYYYMMDD() string {
	t := time.Now().Format("2006/01/02")
	return t
}

func GetFecha() *time.Time {
	t := time.Now()
	return &t
}
