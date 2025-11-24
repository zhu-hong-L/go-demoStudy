package main

//接口的细节化
// 1. 接口的嵌套

// 2. 接口的组合

// 3. 接口的类型断言

// 4. 接口的最佳实践
import "fmt"

type Animal1 interface {
	SetName(string)
}

type Animal2 interface {
	GetName() string
}

type Cat struct {
	Name string
}

func (c *Cat) SetName(name string) {
	c.Name = name
}
func (c Cat) GetName() string {
	return c.Name
}

type Address struct {
	City string
	Country string
}
func main() {

	
	// c := &Cat{Name: "Tom"}
	// var a Animal1 = c
	// var b Animal2 = c
	
	// fmt.Println(b.GetName())
	// a.SetName("Jerry")
	// fmt.Println(b.GetName())

	var userInfo = make(map[string]interface{}, 0)
	userInfo["name"] = "Tom"
	userInfo["age"] = 18
	userInfo["height"] = 1.75
	userInfo["hobby"] = []string{"跳舞","唱歌"}
	fmt.Println(userInfo)
	fmt.Println(userInfo["name"])
	fmt.Println(userInfo["hobby"])	
	fmt.Println(userInfo["hobby"].([]string)[0])

	var address = Address{City: "Beijing", Country: "China"}
	userInfo["address"] = address
	fmt.Println(address.City)
	fmt.Println(userInfo["address"].(Address).City)



}