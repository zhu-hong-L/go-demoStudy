package main

//演示go语言的基本语法
import (
	"fmt"
	"strconv"
)
func main() {
	//1.类型转换
	// var i int = 100
	// var f float32 = float32(i)
	// fmt.Printf("i:%v f:%v\n",i,f)	

	// var a float32 = 1.23456789
	// var b float64 = 20
	// fmt.Printf("a:%v b:%v a+b:%v\n",a,b,float64(a)+b)

	//2.其他类型转换为string类型
	// var a int = 100
	// var b float32 = 1.23456789
	// var c bool = true
	// var d string = fmt.Sprintf("a:%v b:%v c:%v",a,b,c)
	// fmt.Printf("d:%v\n",d)

	//使用strconv包来进行类型转换
	// 	var a int = 20
	// 	var  b  string = strconv.FormatInt(int64(a),10)
	// 	fmt.Printf("%s--%T\n",b,b)
	// 	var c  string = strconv.Itoa(a)
	// 	fmt.Printf("%s--%T\n",c,c)

	//3.string类型转换为其他类型
	str := "123456"
	
	strInt,_ := strconv.ParseInt(str, 10, 64)
	b := 20
	num := strInt + int64(b)
	fmt.Printf("%v--%T\n",num,num)




 }