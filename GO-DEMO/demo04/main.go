package main

//数组的定义和使用
import (
	"fmt"
	"sort"
)

func main() {

	fmt.Println("hello world")
	// var arr [3]int
	// arr[0] = 10
	// arr[1] = 20
	// arr[2] = 30
	// fmt.Println(arr)

	//切片的定义和使用
	// sliceA := []int{1, 2, 3, 4, 5}
	// sliceB := sliceA[1:3]
	// fmt.Printf("%v-- %v--%v\n",sliceB,len(sliceB),cap(sliceB))

	//切片的扩容
	// sliceA := []int{1, 2, 3, 4, 5}
	// sliceB := sliceA[1:3]
	// fmt.Printf("%v-- %v--%v\n",sliceB,len(sliceB),cap(sliceB))

	// sliceB = append(sliceB, 6)
	// fmt.Printf("%v-- %v--%v\n",sliceB,len(sliceB),cap(sliceB))

	//切片的拷贝
	// sliceA := make([]int,4,8)
	// fmt.Printf("%v-- %v--%v\n",sliceA,len(sliceA),cap(sliceA))

	// sliceA = append(sliceA, 100,200,300,500,600)
	// fmt.Printf("%v-- %v--%v\n",sliceA,len(sliceA),cap(sliceA))

	// sliceB := sliceA[5:]
	// sliceC := append(sliceA,sliceB...)
	// fmt.Printf("%v-- %v--%v\n",sliceC,len(sliceC),cap(sliceC))

	//切片的排序
	sliceA := []int{10, 35,56,89,62,20, 30,95,24,14, 40, 50}
	stringSlice := []string{"a","b","d","e","f","t","u","v","w","n","o","p","q","c","m","r","s","g","h","i","j","k","l","x","y","z"}
	fmt.Println(sliceA)
	fmt.Println(stringSlice)
	//排序
	// for i := 0; i < len(sliceA); i++ {
	// 	for j := 0; j < len(sliceA) - 1 - i; j++ {
	// 		if sliceA[j] > sliceA[j+1] {
	// 			sliceA[j], sliceA[j+1] = sliceA[j+1], sliceA[j]
	// 		}
	// 	}
		
	// }
	// fmt.Println(sliceA)

	// fmt.Println("使用sort排序")
	// //排序
	// sort.Ints(sliceA)
	// fmt.Println(sliceA)

	// fmt.Println("使用sort排序-降序")
	// sort.Sort(sort.Reverse(sort.IntSlice(sliceA)))
	// fmt.Println(sliceA)

	fmt.Println("使用sort排序-字符串")
	sort.Strings(stringSlice)
	fmt.Println(stringSlice)
	fmt.Println("使用sort排序-字符串-降序")
	sort.Sort(sort.Reverse(sort.StringSlice(stringSlice)))
	fmt.Println(stringSlice)



}