package main

import (
	"fmt"
	"sync"
)

//题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。

func main() {
	num := 9
	odd := make(chan int)
	enev := make(chan int)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		for i := 1; i <= num; i += 2 {
			<-enev
			fmt.Println("奇数协程-> ", i)
			if i+1 <= num {
				odd <- 0
			}
		}
		defer func() {
			wg.Done()
		}()
	}()
	go func() {
		for i := 2; i <= num; i += 2 {
			<-odd
			fmt.Println("偶数协程-> ", i)
			if i+1 <= num {
				enev <- 0
			}
		}
		defer func() {
			wg.Done()
		}()
	}()
	enev <- 0
	wg.Wait()
}
