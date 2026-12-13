package main

import "fmt"

func formatSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d Б", bytes)
	}
	if bytes < 1024*1024 {
		kb := float64(bytes) / 1024
		return fmt.Sprintf("%.1f КБ", kb)
	}
	if bytes < 1024*1024*1024 {
		mb := float64(bytes) / 1024 / 1024
		return fmt.Sprintf("%.1f МБ", mb)
	}
	gb := float64(bytes) / 1024 / 1024 / 1024
	return fmt.Sprintf("%.1f ГБ", gb)
}