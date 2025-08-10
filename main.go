package main

import (
	"fmt"
	"time"

	"github.com/go_task2/chapter1"
	"github.com/go_task2/chapter2"
	"github.com/go_task2/chapter3"
	"github.com/go_task2/chapter4"
	"github.com/go_task2/chapter5"
)

func main() {
	fmt.Println("begin----------------------- task2 -----------------------------")
	fmt.Println("【task2 题1】")
	num1 := 1
	fmt.Printf("out PtrModify(), before handle, num = %v\n", num1)
	chapter1.PtrModify(&num1)
	fmt.Printf("out PtrModify(), after handle, num = %v\n", num1)

	fmt.Println("【task2 题2】")
	slice2 := []int{1, 2, 3, 4, 5}
	fmt.Printf("out SliceModify(), before handle, nums = %v\n", slice2)
	chapter1.SliceModify(slice2)
	fmt.Printf("out SliceModify(), after handle, nums = %v\n", slice2)

	fmt.Println("【task2 题3】")
	chapter2.PrintOdd_even()

	fmt.Println("【task2 题4】")
	scheduler := chapter2.NewScheduler(4, 100) // 4个协程，任务队列容量100
	scheduler.Start()

	// 提交任务
	tasks := []func(){
		func() { time.Sleep(1 * time.Second) },
		func() { time.Sleep(2 * time.Second) },
		func() { fmt.Println("Task 3 executed") },
	}
	for _, task := range tasks {
		scheduler.Submit(task)
	}

	// 停止调度器并获取结果
	results := scheduler.Stop()
	for _, res := range results {
		fmt.Printf("Task %d took %v\n", res.TaskID, res.Duration)
	}

	fmt.Println("【task2 题5】")
	var s chapter3.Shape = chapter3.Rectangle{Width: 2, Height: 1}
	s.Area()
	s.Perimeter()

	s = chapter3.Circle{Radius: 1}
	s.Area()
	s.Perimeter()

	fmt.Println("【task2 题6】")
	e := chapter3.Employee{
		EmployeeID: 11,
		Person: chapter3.Person{
			Name: "kevin",
			Age:  18,
		},
	}
	e.PrintInfo()

	fmt.Println("【task2 题7】")
	chapter4.ChanTest1()

	fmt.Println("【task2 题8】")
	chapter4.ChanTest2()

	fmt.Println("【task2 题9】")
	chapter5.LockTest1()

	fmt.Println("【task2 题10】")
	chapter5.LockTest2()
	fmt.Println("---------------------------- task2 --------------------------end")
}
