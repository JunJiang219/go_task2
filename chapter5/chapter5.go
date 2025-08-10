package chapter5

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func LockTest1() {
	num := 0
	var m sync.Mutex
	var wg sync.WaitGroup
	plusOne := func() {
		for i := 0; i < 1000; i++ {
			m.Lock()
			num += 1
			m.Unlock()
		}
		wg.Done()
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go plusOne()
	}

	wg.Wait()

	fmt.Printf("current num = %v\n", num)
}

func LockTest2() {
	var num atomic.Uint32
	var wg sync.WaitGroup
	plusOne := func() {
		for i := 0; i < 1000; i++ {
			num.Add(1)
		}
		wg.Done()
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go plusOne()
	}

	wg.Wait()

	fmt.Printf("current num = %v\n", num)
}
