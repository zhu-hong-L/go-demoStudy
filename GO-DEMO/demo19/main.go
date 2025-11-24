package main

import (
	"fmt"	
)

type Numbers interface{
	int32 | int64 | float32 | float64
}

func Add [T Numbers](a,b T) T {
	return a + b
}

type Container[T any] struct{
	value T
}

func (c *Container[T])Set(value T){
	c.value = value
}
func (c *Container[T])Get()T{
	return c.value
}

//泛型参数的实现
func getDate[T any](value T) T {
	return value
} 

func main() {
	// str := getDate[string]("this is a string")
	// fmt.Println(str)

	// num := getDate[int](100)
	// fmt.Println(num)

	// bool := getDate[bool](true)
	// fmt.Println(bool)	
	// var num = Add(10,12.5)
	// fmt.Println(num)
	var c  Container[int]
	c.Set(126)
	fmt.Println(c.Get())
	var cStr  Container[string]
	cStr.Set("hello")
	fmt.Println(cStr.Get())
}
