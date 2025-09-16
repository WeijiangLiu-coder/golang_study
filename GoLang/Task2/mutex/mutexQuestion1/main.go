package main

import (
	"fmt"
	"strconv"
	"sync"
)

//题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。
//启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。

var (
	mutex   sync.Mutex
	counter int = 0
)

func addCounter(str string) {
	mutex.Lock()
	defer mutex.Unlock()
	counter++
}

func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(str string) {
			defer func() {
				wg.Done()
			}()
			for i := 1; i <= 1000; i++ {
				addCounter(str)
			}
		}(strconv.Itoa(i))
	}
	wg.Wait()
	fmt.Println("main -> ", counter)

}
