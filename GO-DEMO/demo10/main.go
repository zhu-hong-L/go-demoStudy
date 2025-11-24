package main

/* 
结构体和json的相互转换
encoding/json
结构体转换为json格式
json.Marshal(c1)
json格式转换为结构体
json.Unmarshal([]byte(str), &c1)

*/
import (
	"encoding/json"
	"fmt"
)

// 结构体
type Person struct {
	name    string
	age     int
	sex     string
	address string
	hobby   []string
	map1    map[string]string
}

func (p Person) play() {
	fmt.Printf("%v在玩耍\n", p.name)
}

type Student struct {
	Id   int    `json:"id"`
	Age  int    `json:"age"`
	Name string `json:"name"`
}

type Class struct {
	Title    string    `json:"title"`
	Students []Student `json:"students"`
}

type School struct {
	SchoolName string  `json:"schoolName"`
	Address    string  `json:"address"`
	Classes    []Class `json:"classes"`
}

// func (s Student) run() {
// 	fmt.Printf("%v在%v跑步\n", s.name, s.school)
// }

func (p Person) personInfo() {
	fmt.Printf("名字：%v,年龄：%v\n", p.name, p.age)
}

func (p *Person) changeName(newName string) {
	p.name = newName
}

func main() {

	// var p1 Person
	// p1.name = "张三"
	// p1.age = 20
	// p1.sex = "男"
	// p1.address = "北京市"
	// fmt.Printf("值为%v,类型为：%T,地址为%p\n", p1, p1, &p1) //值为{张三 20 男 北京市},类型为：main.Person,地址为0x148a120

	// p2 := Person{
	// 	name:    "李四",
	// 	age:     30,
	// 	sex:     "女",
	// 	address: "上海市",
	// }
	// fmt.Printf("值为%v,类型为：%T,地址为%p\n", p2, p2, &p2) //值为{李四 30 女 上海市},类型为：main.Person,地址为0x148a180

	// p3 := &Person{}
	// p3.name = "王五"
	// p3.age = 40
	// p3.sex = "男"
	// p3.address = "深圳市"
	// fmt.Printf("值为%v,类型为：%T,地址为%p\n", *p3, p3, p3) //值为{王五 40 男 深圳市},类型为：*main.Person,地址为0x148a1e0

	//调用方法
	// p3 := Person{
	// 	name: "王五",
	// 	age:  40,
	// }
	// p3.hobby = make([]string, 3,6)
	// p3.hobby[0] = "篮球"
	// p3.hobby[1] = "足球"
	// p3.hobby[2] = "跑步"
	// p3.map1 = make(map[string]string)

	// 	p3.map1["address"] = "深圳市"
	// 	p3.map1["phone"] = "1234567890"

	// p3.personInfo() //名字：王五,年龄：40

	// p3.changeName("赵六")
	// p3.personInfo() //名字：赵六,年龄：40

	// fmt.Printf("%#v",p3)

	//结构体的嵌套
	// p4 := Student{
	// 	Person: Person{
	// 		name: "王五",
	// 		age:  40,
	// 	},
	// 	school: "清华大学",
	// }
	// p4.run()
	// p4.play()

	//结构体转换为json格式

	// s2 := Student{
	// 	School: "清华大学",
	// 	Address: "北京市",
	// }
	// fmt.Printf("%#v\n", s2)
	// jsonStr,_ := json.Marshal(s2)
	// fmt.Printf("%v\n",jsonStr)
	// stringStr := string(jsonStr)
	// fmt.Printf("%v\n",stringStr)

	//json格式转换为结构体
	// var str = `{"School":"北京大学","Address":"北京市"}`
	// fmt.Printf("%v\n", str)
	// var s1 Student
	// err := json.Unmarshal([]byte(str), &s1)
	// if err != nil {
	// 	fmt.Printf("json格式转换为结构体失败，错误信息为：%v\n", err)
	// }
	// fmt.Printf("%#v\n", s1)

	//结构体嵌套和json格式转换
	// s1 := School{
	// 	SchoolName: "清华大学",
	// 	Address: "北京市",
	// 	Classes: []Class{
	// 		{
	// 			Title: "001班",
	// 			Students: []Student{
	// 				{
	// 					Id: 1,
	// 					Age: 18,
	// 					Name: "张三",
	// 				},
	// 				{
	// 					Id: 2,
	// 					Age: 20,
	// 					Name: "李四",
	// 				},
	// 			},
	// 		},
	// 		{
	// 			Title: "002班",
	// 			Students: []Student{
	// 				{
	// 					Id: 3,
	// 					Age: 19,
	// 					Name: "王五",
	// 				},
	// 				{
	// 					Id: 4,
	// 					Age: 21,
	// 					Name: "赵六",
	// 				},
	// 			},
	// 		},
	// 	},
	// }
	// fmt.Printf("%#v\n",s1)
	// jsonStr,_ := json.Marshal(s1)
	// fmt.Printf("%v\n",string(jsonStr))

	// c1 := Class{
	// 	Title:    "001班",
	// 	Students: make([]Student, 3),
	// }
	// for i := 1; i < 5; i++ {
	// 	s := Student{
	// 		Id:   i,
	// 		Age:  20,
	// 		Name: fmt.Sprintf("%d", i),
	// 	}
	// 	c1.Students = append(c1.Students, s)
	// }
	// // fmt.Printf("%#v\n", c1)
	// jsonStr, err := json.Marshal(c1)
	// if err != nil {
	// 	fmt.Printf("json格式转换失败，错误信息为：%v\n", err)
	// }
    // str :=string(jsonStr)
	// fmt.Println(str)

	// 从json字符串中解析结构体
	var str = `{"title":"001班","students":[{"id":1,"age":20,"name":"1"},{"id":2,"age":20,"name":"2"},{"id":3,"age":20,"name":"3"},{"id":4,"age":20,"name":"4"}]}`
	fmt.Printf("%v\n", str)
	var c1 Class
	err := json.Unmarshal([]byte(str), &c1)
	if err != nil {
		fmt.Printf("json格式转换为结构体失败，错误信息为：%v\n", err)
	}
	fmt.Printf("%#v\n", c1)


}

