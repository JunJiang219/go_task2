package chapter1

import "fmt"

// 指针
func PtrModify(num *int) int {
	fmt.Printf("in PtrModify(), before handle, num = %v\n", *num)
	*num += 10
	fmt.Printf("in PtrModify(), after handle, num = %v\n", *num)
	return *num
}

// 切片
func SliceModify(nums []int) []int {
	fmt.Printf("in SliceModify(), before handle, nums = %v\n", nums)
	for i, v := range nums {
		nums[i] = v * 2
	}
	fmt.Printf("in SliceModify(), after handle, nums = %v\n", nums)
	return nums
}
