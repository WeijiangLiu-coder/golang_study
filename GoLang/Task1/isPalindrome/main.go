package main

import (
	"strconv"
	"strings"
)

// 回文数
func isPalindrome(x int) bool {
	str := strconv.Itoa(x)
	var strBuilder strings.Builder
	for i := len(str) - 1; i >= 0; i-- {
		strBuilder.WriteByte(str[i])
	}
	result := strBuilder.String()
	if strings.Compare(result, str) == 0 {
		return true
	}
	return false
}
func isPalindrome2(x int) bool {
	str := strconv.Itoa(x)
	for i := 0; i < len(str); i++ {
		if str[i] != str[len(str)-i-1] {
			return false
		}
	}
	return true
}
