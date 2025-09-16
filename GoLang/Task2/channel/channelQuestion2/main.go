package main

import (
	"fmt"
	"sync"
)

// 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
func main() {
	chin := make(chan int, 5)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer func() {
			wg.Done()
			close(chin)
		}()
		for i := 1; i <= 100; i++ {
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
