package main


//反射的使用
import (
	"fmt"
	"sync"
	"reflect"
	
)
type MyInt int

type Person struct {
	Name string
	Age  int
}

var wg sync.WaitGroup

func reflectFn(x interface{}){
	//1.获取反射值对象
	v := reflect.ValueOf(x)
	//2.获取反射类型对象
	t := reflect.TypeOf(x)

	fmt.Printf("v=%v,t=%v\n",v,t)
	fmt.Printf("类型是%v,类型名称是%v,类型种类是%v \n",t,t.Name(),t.Kind())
}

func reflectValue(x interface{}){
	
	t := reflect.ValueOf(x)
	kind := t.Kind()

	switch kind {
	case reflect.Int:
		fmt.Println(t.Int())
		fmt.Println(kind)

	case reflect.String:
		fmt.Println(t.String())
		fmt.Println(kind)
	case reflect.Bool:
		fmt.Println(t.Bool())
		fmt.Println(kind)
	default:
		fmt.Println("未知类型")
	}		
}

func reflectSetValue(x interface{},value interface{}){
	defer func(){
		if err := recover();err != nil{
			fmt.Println("反射修改变量值时发生错误:",err)
		}
	}()
	
	//1.获取反射值对象
	v := reflect.ValueOf(x)
	fmt.Println("v的值为：",v.Elem())
	fmt.Println("v.Elem()的类型为：",v.Elem().Kind())
	kind := v.Kind()
	if kind != reflect.Ptr{
		fmt.Println("不是指针类型")
		return
	}
	if(v.Elem().Kind() == reflect.Int){
		v.Elem().Set(reflect.ValueOf(value))
	}else {
	fmt.Println("不是int类型")
	return
}	//v.SetInt(123)
	
	fmt.Println(v.Elem().Int())
}

func main() {
	// var a = 12
	// var b = "str"
	// var c = 12.3
	// var d = true
	// var e = Person{"tom",12}
	// var f MyInt = 12 
	// reflectFn(a)
	// reflectFn(b)
	// reflectFn(c)
	// reflectFn(d)
	// reflectFn(e)
	// reflectFn(f)
	// var g = [5]int{1,2,3,4,5}
	// reflectFn(g)
	// var h = []int{1,2,3,4,5}
	// reflectFn(h)

	// var x = 12
	// var y = "string"
	// var z = true
	// reflectValue(x)
	// reflectValue(y)
	// reflectValue(z)

	//反射修改变量的值
	var a = 12
	fmt.Println(a)
	reflectSetValue(&a,123)
	fmt.Printf("反射修改后的值为%v\n",a)
}
