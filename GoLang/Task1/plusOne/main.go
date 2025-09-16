package plusOne

func plusOne(digits []int) []int {
	if len(digits) == 0 {
		return []int{}
	}
	up := 0
	for i := len(digits) - 1; i >= 0; i-- {
		if i == len(digits)-1 {
			if digits[i]+1 >= 10 {
				digits[i] = 0
				up++
			} else {
				digits[i] = digits[i] + 1
				break
			}
		} else {
			if digits[i]+1 >= 10 {
				digits[i] = 0
			} else {
				digits[i] = digits[i] + 1
				up = 0
				break
			}
		}
	}
	if up != 0 {
		digits = append([]int{1}, digits...)
	}
	return digits
}
