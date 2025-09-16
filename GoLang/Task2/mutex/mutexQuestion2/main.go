package main

import (
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
)

//题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。
//启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。

var (
	counter int64 = 0
)

func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(str string) {
			defer func() {
				wg.Done()
			}()
			for i := 1; i <= 1000; i++ {
				atomic.AddInt64(&counter, 1)
			}
		}(strconv.Itoa(i))
	}
	wg.Wait()
	fmt.Println("main -> ", counter)

}
