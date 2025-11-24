package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup
//goroutine 示例 互斥锁
var count = 0
// 互斥锁
var mutex sync.Mutex
var m = make(map[int]int,0)
func test(num int) {
	mutex.Lock()
	defer mutex.Unlock()	
	sum := 1
for i := 1; i <= num; i++ {
	sum *= i
}
	m[num] = sum
	
	time.Sleep(time.Millisecond)
	wg.Done()
}
//读写锁
var rwmutex sync.RWMutex
func Write(){
	rwmutex.Lock()
	defer rwmutex.Unlock()
	fmt.Println("写操作进行中。。。")
	time.Sleep(time.Second)
	wg.Done()

}
func Read(){
	rwmutex.RLock()
	defer rwmutex.RUnlock()
	fmt.Println("读操作进行中。。。")
	time.Sleep(time.Second)
	wg.Done()

}
func main() {
	
	// for i := 0; i < 20; i++ {
	// 	wg.Add(1)
	// 	go test(i)
	// }
	// wg.Wait()
	// fmt.Println("m=",m)
	// fmt.Println("进程结束。。")


	for i := 0; i < 10; i++ {
		wg.Add(1)
		go Write()
	}
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go Read()
	}
	wg.Wait()
	fmt.Println("进程结束。。")

}