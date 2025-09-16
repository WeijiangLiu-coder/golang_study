package main

import "fmt"

// 给你一个 非空 整数数组 nums ，除了某个元素只出现一次以外，其余每个元素均出现两次。
// 找出那个只出现了一次的元素。
// 解法一
func singleNumber(nums []int) int {
	numsMap := make(map[int]int, len(nums))
	for _, num := range nums {
		numsMap[num]++
	}
	for k, v := range numsMap {
		if v == 1 {
			return k
		}
	}
	return -1
}

// 解法二
func singleNumberPro(nums []int) (res int) {
	for _, num := range nums {
		res ^= num
	}
	return
}
func main() {
	nums := []int{2, 2, 3}
	fmt.Println(singleNumber(nums))
}
