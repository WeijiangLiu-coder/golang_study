package main

import "sort"

func merge(intervals [][]int) [][]int {
	var (
		k1 = 0
		k2 = 1
	)
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] < intervals[j][1]
		} else {
			return intervals[i][0] < intervals[j][0]
		}
	})
	for k2 < len(intervals) {
		if intervals[k2][0] <= intervals[k1][1] || (intervals[k2][1] >= intervals[k1][1] && intervals[k2][0] == intervals[k1][0]) {
			if intervals[k1][1] <= intervals[k2][1] {
				intervals[k1][1] = intervals[k2][1]
			}
			intervals[k1+1] = intervals[k2]
			k2++
		} else {
			intervals[k1+1] = intervals[k2]
			k1++
			k2++
		}
	}
	return intervals[:k1+1]
}
func main() {
	intervals := [][]int{
		{1, 3},
		{2, 6},
		{8, 10},
		{15, 18},
	}
	merge(intervals)
}
