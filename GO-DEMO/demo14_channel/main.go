package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

// 写入数据
func fn1(ch chan<- int) {
	for i := 1; i <= 10; i++ {
		ch <- i
		fmt.Printf("【写入】数据%v成功\n", i)
		time.Sleep(time.Millisecond * 50)
	}
	wg.Done()
	close(ch)
}

// 读取数据
func fn2(ch <-chan int) {
	for data := range ch {

		fmt.Printf("【读取】数据%v成功\n", data)
		time.Sleep(time.Millisecond * 50)
	}
	wg.Done()

}
func main() {
	//1.单向管道
	// ch := make(chan int,10)
	// start := time.Now()
	// wg.Add(1)
	// go fn1(ch)
	// wg.Add(1)
	// go fn2(ch)
	// wg.Wait()
	// end := time.Now()
	// fmt.Println("结束进程。。")
	// fmt.Printf("耗时%v\n",end.Sub(start))

	//2.多路复用
	intChan := make(chan int, 10)
	for i := 0; i < 10; i++ {
		intChan <- i
	}

	stringChan := make(chan string, 5)
	for i := 0; i < 5; i++ {
		stringChan <- fmt.Sprintf("data%v", i)
	}

	for {
		select {
		case v := <-intChan:
			fmt.Printf("从intChan读取数据%v\n", v)
		case v := <-stringChan:
			fmt.Printf("从stringChan读取数据%v\n", v)
		default:
			fmt.Println("没有数据可读")
			return
		}
	}

}
