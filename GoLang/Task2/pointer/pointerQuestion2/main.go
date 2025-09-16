package main

import "fmt"

// 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
func function(nums *[]int) {
	for index, value := range *nums {
		(*nums)[index] = value * 2
	}
}
func main() {
	nums := []int{1, 2, 34, 4, 5, 6, 7, 8, 9, 9, 9}
	function(&nums)
	fmt.Println(nums)
}
