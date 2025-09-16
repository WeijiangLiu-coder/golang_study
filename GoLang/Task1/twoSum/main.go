package main

func twoSum(nums []int, target int) []int {
	intmap := map[int]int{}
	for key, value := range nums {
		if index, ok := intmap[target-value]; ok {
			return []int{key, index}
		}
		intmap[value] = key
	}
	return nil
}

func main() {
	twoSum([]int{-1, -2, -3, -4, -5}, -8)
}
