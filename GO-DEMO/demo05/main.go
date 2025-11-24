package main

//map的定义和使用
import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("hello world")

	// var userInfo = make(map[string]string)
	// userInfo["username"] = "张三"

	// userInfo["age"] = "18"

	// userInfo["sex"] = "男"

	// fmt.Println(userInfo)
	// fmt.Println(userInfo["username"])

	//第二种声明方式
	// userInfo := map[string]string{
	// 	"username": "张三",
	// 	"age": "18",
	// 	"sex": "男",
	// }
	// fmt.Println(userInfo)
	// fmt.Println(userInfo["username"])

	// for k,v := range userInfo {

	// 	fmt.Printf("%v:%v\n",k,v)

	// }

	//map类型的crud
	// userInfo := map[string]string{
	// 	"username": "张三",
	// 	"age": "18",
	// 	"sex": "男",
	// }
	// fmt.Println(userInfo)
	// fmt.Println(userInfo["username"])

	// userInfo["phone"] = "13800000000"
	// fmt.Println(userInfo)
	// fmt.Println(userInfo["phone"])

	// userInfo["phone"] = ""
	// fmt.Println(userInfo)
	// fmt.Println(userInfo["phone"])

	// v,ok := userInfo["phone1"]
	// fmt.Printf("值为：%v:状态为：%v\n",v,ok)

	// value,ok := userInfo["username"]
	// fmt.Printf("值为：%v:状态为：%v\n",value,ok)

	//删除map中的元素
	//  userInfo := map[string]string{
	// 	"username": "张三",
	// 	"age": "18",
	// 	"sex": "男",
	// 	"phone": "13800000000",
	// }
	// fmt.Println(userInfo)
	// delete(userInfo,"sex")
	// fmt.Println(userInfo)


	//定义一个map类型的切片
	// userInfo := make([]string ,3 ,3)
	// fmt.Printf("%v",userInfo)
	// userInfo := make([]map[string]string ,3,3)
	// if(userInfo[0] == nil){
	// 	userInfo[0] = make(map[string]string)
	// 	userInfo[0]["username"] = "张三"
	// 	userInfo[0]["age"] = "18"
	// 	userInfo[0]["sex"] = "男"
	// }
	// if(userInfo[1] == nil){
	// 	userInfo[1] = make(map[string]string)
	// 	userInfo[1]["username"] = "李四"
	// 	userInfo[1]["age"] = "20"
	// 	userInfo[1]["sex"] = "男"
	// }
	// if(userInfo[2] == nil){
	// 	userInfo[2] = make(map[string]string)
	// 	userInfo[2]["username"] = "王五"
	// 	userInfo[2]["age"] = "22"
	// 	userInfo[2]["sex"] = "女"
	// }

	// fmt.Printf("%v",userInfo)
	// for _, v := range userInfo {
	// 	fmt.Println(v)
	// 	for k, v := range v {
	// 		fmt.Printf("key为：%v:值为：%v\n",k,v)
	// 	}
	// }

	//定义一个切片类型的map
	// userInfo := make(map[string][]string)
	// userInfo["username"] = []string{"张三"}
	// userInfo["hobby"] = []string{"篮球","足球","跑步"}
	// fmt.Println(userInfo)

	// for k, v := range userInfo {
	// 	fmt.Printf("key为：%v,值为：%v\n",k,v)
	// 	for key, value := range v {
	// 		fmt.Printf("key为：%v:值为：%v\n",key,value)
			
	// 	}
	// }

	//写一个统计衣蛾字符窜的单词出现的次数
	str := "hello world hello go"
	wordStr := strings.Split(str," ")
	fmt.Println(wordStr)

	strMap := make(map[string]int)
	for _, v := range wordStr {
		strMap[v]++
	}
	fmt.Println(strMap)





}
