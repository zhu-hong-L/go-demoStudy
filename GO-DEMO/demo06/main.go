package main

//函数的使用
import (
	"fmt"

)



func add(a int,b int) int {
	return a + b
}
func sub(a int,b int) int {
	return a - b
}

func calc1(x,y int ,op CalcType) int {
	if(op == nil) {
		return 0
	}
	return op(x,y)
}

type CalcType func(int,int) int

func calc(o string) CalcType {
	switch o {
		case "+" :
			return add
		case "-" :
			return sub
		default :
			return nil
	}
}

func main() {
	//自定义函数
	// var c Calc
	// c = add
	// fmt.Println(c(10,20))
	// c = sub
	// fmt.Println(c(10,20))
    var s = calc1(10,20,calc("*"))
    fmt.Println(s)
}