package main

import (
	"fmt"
	"sync"
)

// 题目 ：编写一个程序，使用通道实现两个协程之间的通信。
// 一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来
func main() {
	chin := make(chan int, 5)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer func() {
			wg.Done()
			close(chin)
		}()
		for i := 1; i <= 10; i++ {
			chin <- i
		}
	}()
	go func() {
		defer func() {
			wg.Done()
		}()
		for item := range chin {
			fmt.Println(item)
		}
	}()

	wg.Wait()
}
