package main

//函数的进一步学习：panic和recover
import (
	"errors"
	"fmt"
)

func fn() int {
	var a int
	defer func() {
		a++
	}()
	return a
}

func fn1() (a int) {
	defer func() {
		a++
	}()
	return a
}

func fn2(a, b int) int {
	defer func() {
		err := recover()
		if err != nil {
			fmt.Println("err:", err)
		}

	}()
	return a / b
}

func readFile(fileName string) error {
	if fileName == "main.go" {

		return nil

	}else {
		return errors.New("文件读取失败")
	}
}
func fn3(){
	defer func() {
		err := recover()
		if err != nil {
			fmt.Println("给管理员发送邮件")
		}
		
	}()
	err := readFile("xxx.go")
	if err != nil {
		panic(err)
	}
	
}
func main() {
	// fmt.Println("开始")
	// defer fmt.Println(1)
	// defer fmt.Println(2)
	// defer fmt.Println(3)
	// fmt.Println("结束")

	// fmt.Println(fn())
	// fmt.Println(fn1())

	// fmt.Println(fn2(10, 0))

	fn3()
	fmt.Println("继续执行")

}
