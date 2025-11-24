package main

//接口的使用

import "fmt"

type Usber interface {
	// Start()
	// Stop()
	Start1()
	Stop1()
}
type Computer struct {
}

// func (c Computer) work(usb Usber) {
// 	if _, ok := usb.(Phone); ok {
// 		fmt.Printf("%s is a phone\n", usb.(Phone).Name)
// 		usb.Start()
// 	} else if _, ok := usb.(Camera); ok {
// 		fmt.Printf("%s is a camera\n", usb.(Camera).Name)
// 		usb.Stop()
// 	}

// }

//结构体：手机
type Phone struct {
	Name string
}

// func (p Phone) Start() {
// 	fmt.Printf("%s is started\n", p.Name)
// }
// func (p Phone) Stop() {
// 	fmt.Printf("%s is stopped\n", p.Name)
// }

func (p *Phone)Start1(){
	fmt.Printf("%s started\n", p.Name)
}
func (p *Phone)Stop1(){
	fmt.Printf("%s  stopped\n", p.Name)
}

//结构体：照相机
// type Camera struct {
// 	Name string
// }

// func (c Camera) Start() {
// 	fmt.Printf("%s is started\n", c.Name)
// }
// func (c Camera) Stop() {
// 	fmt.Printf("%s is stopped\n", c.Name)
// }

func main() {
	// c := Computer{}
	// p := Phone{Name: "iPhone"}

	// c.work(p)

	// Myprint("hello")
	// Myprint(100)
	// Myprint(true)
	// Myprint(Computer{})

	//使用类型断言判断类型
	p := Phone{Name: "iPhone"}
	// camera := Camera{Name: "Nikon"}
	// p.Start()
	// p.Stop()
	
	// camera := Camera{Name: "Nikon"}
	// p.Start1()
	// p.Stop1()

	var p1 Usber = &p

	p1.Start1()
	p1.Stop1()

	

}
