package main

import "fmt"

// fn1 演示值传递：函数内部修改不会影响外部变量
func fn1(x int) {
	x = 10
}

// fn2 演示指针传递：函数内部修改会影响外部变量
func fn2(x *int) {
	*x = 40
}

func main() {
	// 演示值传递
	x := 5
	fn1(x)
	fmt.Println("值传递后:", x) // 输出: 5

	// 演示指针传递
	fn2(&x)
	fmt.Println("指针传递后:", x) // 输出: 40

	// 演示指针变量和内存分配
	var y *int = new(int)
	if y != nil {
		fmt.Println("内存分配失败")
	} else {
		*y = 100
		fmt.Println("指针变量值:", *y) // 输出: 100
	}
}