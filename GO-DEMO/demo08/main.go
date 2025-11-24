package main

//时间函数
import (
	"fmt"
	"time"

)
func main() {
	// fmt.Println("hello world")
	// var timeObj = time.Now()
	// fmt.Println(timeObj.Format("2006-01-02 15:04:05"))

	// var timeObj2 = 1645788800
	// var timeObj1 = time.Unix(int64(timeObj2),0)
	// fmt.Println(timeObj1.Format("2006-01-02 15:04:05"))

	//日期字符串转换为时间
	// var timeStr = "2022-05-26 15:25:56"
	// var tmp = "2006-01-02 15:04:05"
	// timeObj, _ := time.ParseInLocation(tmp, timeStr, time.Local)
	// fmt.Println(timeObj)
	// //时间转换为时间戳
	// fmt.Println(timeObj.Unix())

	//ticker定时器功能
	ticker := time.NewTicker(time.Second)
	n := 5
	for v := range ticker.C {
		n --
		fmt.Println(v)
		if n == 0{
			ticker.Stop()
			break
		}
		
	}

	//
	
}
