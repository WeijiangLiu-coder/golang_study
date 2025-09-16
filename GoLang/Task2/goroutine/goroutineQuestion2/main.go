package main

import "fmt"

//题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。

func main() {
	funs := [3]func() int{
		func() int { return 1 }, // 第一个函数
		func() int { return 2 }, // 第二个函数
		func() int { return 3 }, // 第三个函数
	}

	// 调用数组中的函数
	for _, f := range funs {
		fmt.Println(f())
	}
}
