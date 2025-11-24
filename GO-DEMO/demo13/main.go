package main

import (
	"fmt"

	"sync"
	"time"
)

//goroutine的使用
// 1. 开启一个新的goroutine
// 2. 等待所有goroutine完成
//3.channel的使用

var wg sync.WaitGroup

func test1() {
	for i := 0; i < 10; i++ {
		fmt.Println("test1() 你好，golang - ", i)
		time.Sleep(time.Millisecond * 100)
	}
	wg.Done()

}
func test2() {
	for i := 0; i < 10; i++ {
		fmt.Println("test2() 你好，golang - ", i)
		time.Sleep(time.Millisecond * 100)
	}
	wg.Done()

}

func hello(num int) {
	defer wg.Done()
	for i := 1; i <= 5; i++ {
		fmt.Printf("协程%v打印的第%v条数据\n", num, i)
		time.Sleep(time.Millisecond * 50)
	}

}

var Count int

//计算1-100000000的素数
func sumdb(n int) {
	for num := (n-1)*30000 + 1; num < 30000*n; num++ {
		if num > 1 {
			var flag = true
			for i := 2; i < num; i++ {
				if num%i == 0 {
					flag = false
					break
				}
			}
			if flag {
				Count++
				//fmt.Println(num, "是素数")
			}
		}
	}
	wg.Done()

}
//写入数据
func fn1(ch chan int){
	for i := 1; i <= 10; i++ {
		ch <- i
		fmt.Printf("【写入】数据%v成功\n",i)
		time.Sleep(time.Millisecond * 100)
	}
	wg.Done()
	close(ch)
}
//读取数据
func fn2(ch chan int){
	for data :=range ch{
		 
		fmt.Printf("【读取】数据%v成功\n",data)
		time.Sleep(time.Millisecond * 10)
	}
	wg.Done()
	
}
//向intChan中写入数据
 func putNum(intChan chan int){
	for i := 2; i < 10000; i++ {
		intChan <- i
	}
	close(intChan)
	wg.Done()	
 }

 //从primeChan中存入素数
func primeNum(intChan chan int,primeChan chan int,exitChan chan bool){
	for num := range intChan {
		var flag = true
		for i := 2; i < num; i++ {	
			if num%i == 0 {
				flag = false
				break
			}
		}
		if flag {
			primeChan <- num
		}
	}
	//close(primeChan)
	wg.Done()
	exitChan <- true
}

func printNum(primeChan chan int){
	for num := range primeChan {
		fmt.Printf("素数%v\n",num)
	}
	wg.Done()
}

func main() {
	// 1. 在主线程中，开启一个goroutine，用于打印"Hello, World!"
	// 2. 主线程继续执行其他任务
	// 3. 等待所有goroutine完成 sync.WaitGroup
	// 4. 打印"All goroutines completed"
	//两个问题：1.计算不方便问题？我想开启多个协程，那么统计函数怎么写？
	//2.如何协程之间通信？打印和统计同时进行


	// wg.Add(1)
	// go test1()
	// wg.Add(1)
	// go test2()
	// wg.Wait()
	// numCpu := runtime.NumCPU()
	// //获取CPU的核心数
	// fmt.Println(numCpu)
	// //设置CPU的最大使用数
	// runtime.GOMAXPROCS(numCpu-1)
	// for i := 1; i <= 5; i++ {
	// 	wg.Add(1)
	// 	go hello(i)
	// }

	//1. 多线程求素数
	// timeStart := time.Now()
	// start := time.Now().UnixMilli()
	// for i := 1; i <= 4; i++ {
	// 	wg.Add(1)
	// 	go sumdb(i)
	// }
	// wg.Wait()
	// timeEnd := time.Now()
	//  打印素数的数量
	// fmt.Println("素数的数量为：", Count)
	// fmt.Println("主线程结束。。。")
	// end := time.Now().UnixMilli()
	// // 打印耗时
	// fmt.Println("耗时：", timeEnd.Sub(timeStart))
	// fmt.Println("耗时：", end-start)

	//2.channel的使用
	// 1. 定义一个channel
	// 2. 开启一个新的goroutine，用于向channel发送数据
	// 3. 主线程从channel接收数据
	// 4. 等待所有goroutine完成 sync.WaitGroup
	// 5. 关闭channel
	// 6. 打印"All goroutines completed"
	// ch := make(chan int,4)
	// ch <- 10
	// ch <- 5
	// ch <- 30

	// ch2 := ch
	// ch2 <- 20
	// <-ch
	// <-ch
	// <-ch
	// a := <-ch
	// fmt.Println(a)

	//3.管道并发
	// ch := make(chan int,10)
	// wg.Add(1)
	// go fn1(ch)
	// wg.Add(1)
	// go fn2(ch)
	// wg.Wait()
	// fmt.Println("结束进程。。")
	
	//12000个数据，统计素数-双通道
	intChan := make(chan int,1000)
	primeChan := make(chan int,1000)
	exitChan := make(chan bool,16)


	start := time.Now()
	//向intChan中写入数据
	wg.Add(1)
	go putNum(intChan)
	//从intChan中取出数据，判断是否是素数，如果是，写入primeChan中
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go primeNum(intChan,primeChan,exitChan)
	}

	wg.Add(1)
	//判断是否关闭
	go func(){
		for i:=0;i<16;i++{
		    <-exitChan
		}
		close(primeChan)
		wg.Done()
	}()

	//从primeChan中取出数据，打印
	wg.Add(1)
	go printNum(primeChan)	
	wg.Wait()
	end := time.Now()

	fmt.Println("耗时：",end.Sub(start))
	fmt.Println("进程结束。。。")
	


	
}
