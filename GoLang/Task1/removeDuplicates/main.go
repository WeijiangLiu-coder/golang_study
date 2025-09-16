package removeDuplicates

// 给你一个 非严格递增排列 的数组 nums ，请你 原地 删除重复出现的元素，使每个元素 只出现一次 ，返回删除后数组的新长度。
// 元素的 相对顺序 应该保持 一致 。
// 然后返回 nums 中唯一元素的个数。
func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	var (
		k1 int = 0
		k2 int = 1
	)
	for k2 < len(nums) {
		if nums[k1] == nums[k2] {
			k2++
		} else {
			temp := nums[k2]
			nums[k2] = nums[k1+1]
			nums[k1+1] = temp
			k1++
			k2++
		}
	}
	return k1 + 1
}
