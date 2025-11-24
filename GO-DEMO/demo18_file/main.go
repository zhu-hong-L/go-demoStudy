package main

import (
	"os"
	"fmt"
	"io"
)

//文件的复制有两种方式
//1.ioutil.ReadFile()  ioutil.WriteFile()

//2.os.Open() os.OpenFile()
// buf := make([]byte,1024)
// 2.读取文件-1  sFile.Read(buf)
// 3.写入文件-1  dFile.Write(buf[:n])
// 4.关闭文件 sFile.Close() dFile.Close()



func copyFile(srcFileName string, dstFileName string) error {
	// byteStr,err1 := ioutil.ReadFile(srcFileName)
	// if err1 != nil {
	// 	return err1
	// }
	// err2 := ioutil.WriteFile(dstFileName,byteStr,0666)
	// if err2 != nil {
	// 	return err2
	// }
	// return nil

	sFile, err1 := os.Open(srcFileName)
	if err1 != nil {
		return err1
	}
	defer sFile.Close()
	dFile, err2 := os.OpenFile(dstFileName, os.O_CREATE|os.O_WRONLY, 0666)
	if err2 != nil {
		return err2
	}
	defer dFile.Close()
	buf := make([]byte, 1024)
	for {
		n, err1 := sFile.Read(buf)
		if err1 == io.EOF {
			fmt.Println("文件复制完毕")
			break
		}
		if err1 != nil {
			return err1
		}
		if _,err2 := dFile.Write(buf[:n]);err2 != nil {
			return err2
		}
	}
	return nil
}

func main() {
	//文件的复制

	// srcFileName := "./data/text.txt"
	// dstFileName := "./data/text1.txt"
	// err := copyFile(srcFileName, dstFileName)
	// if err != nil {
	// 	panic(err)
	// }
	// println("文件复制成功")

	//创建目录
	//创建单级目录
	// err := os.Mkdir("./data/test",0666)
	// if err != nil {
	// 	panic(err)
	// }
	//创建多级目录
	// err := os.MkdirAll("./data/test1/test2",0666)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("创建目录成功")

	//删除目录成功
	// err:=  os.Remove("./data/text.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// err := os.RemoveAll("./data/test1")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println("删除文件成功")

	srcFileName := "./data/text1.txt"
	dstFileName := "./data/text.txt"
	error:=  os.Rename(srcFileName,dstFileName)
	if error != nil {

		panic(error)

	}
	fmt.Println("文件重命名成功")

}
