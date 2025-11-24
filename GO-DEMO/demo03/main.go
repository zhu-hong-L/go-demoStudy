package main

//for 循环实例
import (
	"fmt"

)

func main() {
	fmt.Println("hello world")

	//1.打印0-50内的偶数
	
	// number	:= 50
	// for i := 0 ; i < number; i++ {
	// 	if i % 2 == 0 {
	// 		fmt.Println(i)
	// 	}
	// }

	//2.求1 +2 +3 + ... +100的和
	// sum := 0
	// for i:=1;i<=100;i++{
	// 	sum +=i
	// }
	// fmt.Printf("1+2+3+...+100的和是%v",sum)


	//3.打印1-100之间是9的倍数的正数的个数和这些数的和

	// sum := 0
	// count := 0
	// for i:=1;i<=100;i++{
	// 	if i % 9 == 0 {
	// 	count++
	// 	sum += i
	// 	fmt.Printf("%v ",i)
	// 	}
	// }
	// fmt.Printf("1-100之间是9的倍数的正数的个数是%v,这些数的和是%v",count,sum)

	//4.练习5的阶乘
	// sum := 1
	// for i := 1; i <= 5; i++ {
	// 	sum *= i
	
	// }
	// fmt.Printf("5的阶乘是%v",sum)

	//5.打印一个矩形
	// height := 5
	// width := 6
	// for i := 0; i < height; i++ {
	// 	for i := 0; i < width; i++ {
	// 		fmt.Printf("*")
					
	// 	}
	// 	fmt.Printf("\n")
	// }	
	
	//6打印一个三角形
	// for i := 1; i <= 5; i++ {
	// 	for j := 1; j <= i; j++ {
	// 		fmt.Printf("*")
	// 	}
	// 	fmt.Printf("\n")
	// }

	//7.打印一个棱形
	// for i := 1; i < 5; i++ {
	// 	for j := 1; j < 5-i; j++ {
	// 		fmt.Printf(" ")
	// 	}
	// 	for k := 0; k < 2*i-1; k++ {
	// 		fmt.Printf("*")
	// 	}
	// 	fmt.Printf("\n")	
	// }
	// for i := 1; i < 5; i++ {
	// 	for j := 1; j < i; j++ {
	// 		fmt.Printf(" ")
	// 	}
	// 	for k := 0; k < 2*5-1-2*i; k++ {
	// 		fmt.Printf("*")
	// 	}
	// 	fmt.Printf("\n")	
	// }

	//打印九九乘法表
	// for i := 1; i <= 9; i++ {
	// 	for j := 1; j <= i; j++ {
	// 		fmt.Printf("%v*%v=%v ",i,j,i*j)
	// 	}
	// 	fmt.Printf("\n")
	// }

	
	
}