package chapter4

import (
	"fmt"
	"sync"
)

// 不带缓冲的通道
func ChanTest1() {
	var wg sync.WaitGroup
	ch := make(chan int)

	fmt.Println("-----不带缓冲区的通道-----")
	wg.Add(1)
	go func() {
		for i := 1; i <= 10; i++ {
			ch <- i
			fmt.Printf("写入数据++: %v\n", i)
		}
		close(ch)
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		for val := range ch {
			fmt.Printf("读取数据--: %v\n", val)
		}
		wg.Done()
	}()

	wg.Wait()
}

// 带缓冲的通道
func ChanTest2() {
	var wg sync.WaitGroup
	ch := make(chan int, 5)

	fmt.Println("-----带缓冲区的通道-----")
	wg.Add(1)
	go func() {
		for i := 1; i <= 100; i++ {
			ch <- i
			fmt.Printf("写入数据++: %v\n", i)
		}
		close(ch)
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		for val := range ch {
			fmt.Printf("读取数据--: %v\n", val)
		}
		wg.Done()
	}()

	wg.Wait()
}
