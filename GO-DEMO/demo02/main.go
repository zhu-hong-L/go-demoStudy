package main

//逻辑运算
import "fmt"

func test() bool{
		fmt.Println("test...")

		return true
}

func main(){

	// a := 10
	// if a > 9 {
	// 	fmt.Println("执行")
	// }

	// if a > 9 && test() {
	// 	fmt.Println("执行")
	// }
	// if a < 9 && test() {
	// 	fmt.Println("执行")
	// }
	// if a < 9 || test() {
	// 	fmt.Println("执行")
	// }

	// if a > 9 || test() {
	// 	fmt.Println("执行")
	// }

	//位运算
	/* 
	& 按位与运算符两位均为1时，结果才为1
	| 按位或运算符两位有一个为1时，结果为1
	^ 按位异或运算符两位不相同则为1
	~ 按位取反运算符，翻转操作数的每一位，即0变成1，1变成0
	<< 左移n位，右边补0

	>> 右移n位，左边补0
	*/
	// a := 10  //0000 1010
	// b := 20  //0001 0100
	// fmt.Println("a & b =", a & b) //0000 0000 结果为0
	// fmt.Println("a | b =", a | b) //0001 1110 结果为30
	// fmt.Println("a ^ b =", a ^ b) //0001 1110 结果为30
	// fmt.Println("^a =", ^a)	//1111 0101 结果为-11
	// fmt.Println("^b =", ^b)	//1110 1011 结果为-21
	// fmt.Println("a << 2 =", a << 2) //0010 1000 结果为40

	// fmt.Println("a >> 2 =", a >> 2) //0000 0010 结果为2

	//for range 循环
	// var str = "你好 golang"
	// for k,v := range str{
	// 	fmt.Printf("k:%v,v:%c\n",k,v)
		
	// }

// 	var arr = []string{"php","bring","ci"}
// 	for k, v := range arr {
// 		fmt.Printf("k:%v,v:%v\n",k,v)
		
// 	}

//goto 语句
	var n = 30
	for i := 0; i < n; i++ {
		if(i  == 20){
			fmt.Println("i:",i)
			goto label1
		}
	}
	fmt.Println("aaa")
	fmt.Println("bbb")

	label1:
		fmt.Println("label1...")

 }