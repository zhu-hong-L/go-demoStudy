package main

//反射的使用
import (
	"fmt"
	"reflect"
)

type Student struct {
	Name  string `json:"name" xml:"username"`
	Age   int    `json:"age"`
	Score int    `json:"score"`
}

func (s Student) GetStudentInfo() string {
	var str = fmt.Sprintf("姓名：%v,年龄：%v,成绩：%v", s.Name, s.Age, s.Score)
	return str
}
func (s *Student) SetStudentInfo(name string, age int, score int) {
	s.Name = name
	s.Age = age
	s.Score = score
}

func (s Student) PrintStudent(){
	fmt.Println("打印学生信息")
}

// 通过结构体反射获取结构体标签的值
func PrintStudentFiled(x interface{}) {
	t := reflect.TypeOf(x)
	v := reflect.ValueOf(x)
	if t.Kind() != reflect.Struct && t.Elem().Kind() != reflect.Struct {
		fmt.Println("不是结构体类型")
		return
	}
	//1.通过类型变量里面的Filed可以获取到结构体的字段
	field0 := t.Field(0)
	fmt.Println(field0)          //{Name  string json:"name" 0 [0] false}
	fmt.Printf("%#v \n", field0) //reflect.StructField{Name:"Name", PkgPath:"", Type:(*reflect.rtype)(0x7ff735b6b6e0), Tag:"json:\"name\"", Offset:0x0, Index:[]int{0}, Anonymous:false}

	fmt.Println("字段名称：", field0.Name)                   //Name
	fmt.Println("字段类型：", field0.Type)                   //string
	fmt.Println("字段标签：", field0.Tag)                    //json:"name"
	fmt.Println("字段标签中name的值：", field0.Tag.Get("json")) //name
	fmt.Println("字段标签中name的值：", field0.Tag.Get("xml"))  //name

	//2.通过类型变量里面的FiledByName可以获取到结构体的字段
	fmt.Println("--------------")
	filed1, ok := t.FieldByName("Name")
	if ok {
		fmt.Println("字段名称：", filed1.Name) //Name
		fmt.Println("字段类型：", filed1.Type) //string
		fmt.Println("字段标签：", filed1.Tag)  //json:"name"
	}

	//3.通过类型变量里面的NumFiled获取到该结构体有几个字段
	numField := t.NumField()
	fmt.Println("该结构体有几个字段：", numField)

	//4.通过值类型变量来获取字段的值
	fmt.Println("--------------")
	fmt.Println(v.FieldByName("Name"))
	fmt.Println(v.FieldByName("Age"))

	fmt.Println("--------------")

	for i := 0; i < numField; i++ {
		fmt.Printf("属性名称：%v，属性值：%v，属性类型：%v，属性Tag：%v \n", t.Field(i).Name, v.Field(i), t.Field(i).Type, t.Field(i).Tag.Get("json"))
	}

}

func PrintStudentFn(x interface{}) {
	t := reflect.TypeOf(x)
	v := reflect.ValueOf(x)
	//v := reflect.ValueOf(x)
	if t.Kind() != reflect.Struct && t.Elem().Kind() != reflect.Struct {
		fmt.Println("不是结构体类型")
		return
	}

	//1.通过类型变量获取结构体方法
	method0 := t.Method(0)
	fmt.Println(method0) //{StudentInfo  func(main.Student) string <func(main.Student) string Value> 0}
	fmt.Println(method0.Name) //StudentInfo
	fmt.Println(method0.Type) //func(main.Student) string

	//2.通过类型变量获取结构体方法数量,如果传入的值类型，那么无法扫描到指针类型的方法，
	// 指针类型的可以扫描到值类型和指针类型，所以需要传入指针类型
	fmt.Println("--------------")
	method1, _ := t.MethodByName("PrintStudent")
	fmt.Println(method1)
	fmt.Println("--------------")
	numMethod := t.NumMethod()
	fmt.Println("该结构体有几个方法：", numMethod)
	for i := 0; i < numMethod; i++ {
		fmt.Printf("方法名称：%v, 方法类型：%v \n", t.Method(i).Name, t.Method(i).Type)
	}
	//3.通过值类型变量来执行方法（注意使用值变量）
	fmt.Println("------------")
	info := v.MethodByName("GetStudentInfo").Call(nil)
	fmt.Println(info)
	//4.执行方法传入参数
	fmt.Println("----------")
	var params []reflect.Value
	params = append(params, reflect.ValueOf("李四"))
	params = append(params, reflect.ValueOf(18))
	params = append(params, reflect.ValueOf(90))
	v.MethodByName("SetStudentInfo").Call(params) //调用SetStudentInfo方法
	info1 := v.MethodByName("GetStudentInfo").Call(nil)
	fmt.Println(info1)

	//
	
}

//反射修改结构体属性值
func refiledChangeStruct(s interface{}){
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)
	fmt.Println(t.Kind())

	//panic: reflect: Elem of invalid type main.Student
	if t.Kind() != reflect.Ptr {
		fmt.Println("传入的值不是指针类型")
		return
	}else if t.Elem().Kind() != reflect.Struct{
		fmt.Println("传入的值不是结构体指针类型")
		return
	}
	//修改结构体的值
	name := v.Elem().FieldByName("Name")
	if name.IsValid(){
		name.SetString("李四")
	}
	age := v.Elem().FieldByName("Age")
	if age.IsValid(){
		age.SetInt(22)
	}


}

func main() {
	stu1 := Student{
		Name:  "张三",
		Age:   20,
		Score: 90,
	}
	//PrintStudentFiled(stu1)
	//PrintStudentFn(&stu1)
	refiledChangeStruct(&stu1)
	fmt.Printf("%#v",stu1)

}
