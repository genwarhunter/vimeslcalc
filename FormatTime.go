package main

import (
	"fmt"
	"math"
)

func FormatTime(seconds float64) string {
	if math.IsInf(seconds, 0) {
		return "0 секунд"
	}
	if seconds < 60 {
		return fmt.Sprintf("%.2f секунд", seconds)
	} else if seconds < 3600 {
		min := int(seconds) / 60
		sec := int(seconds) % 60
		return fmt.Sprintf("%d мин %d сек", min, sec)
	} else {
		hour := int(seconds) / 3600
		min := (int(seconds) % 3600) / 60
		sec := int(seconds) % 60
		return fmt.Sprintf("%d ч %d мин %d сек", hour, min, sec)
	}
}
