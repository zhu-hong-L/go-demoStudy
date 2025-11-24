package main

import (
	// "io"
	//"bufio"
	"fmt"
	
	"os"
	// "bufio"
)

// 演示文件操作
func main() {

	// 1.打开文件
	// file, err := os.Open("./data/text.txt")
	// if err != nil {

	// 	panic(err)

	// }
	// defer file.Close()
	// fmt.Println(file) //&{0xc00019c788}

	//2.读取文件-1
	// var strSlice []byte
	// buf := make([]byte, 64)
	// for {
	// 	n, err := file.Read(buf)
	// 	if err == io.EOF {
	// 		fmt.Println("文件读取完毕")
	// 		break
	// 	}
	// 	if err != nil {
	// 		panic(err)

	// 	}
	// 	strSlice = append(strSlice, buf[:n]...)
	// }
	// fmt.Println(string(strSlice))

	//2.读取文件-2
	// reader := bufio.NewReader(file)
	// var fileStr string
	// for {
	// 	str, err := reader.ReadString('\n')
	// 	if err == io.EOF {
	// 		fileStr += str
	// 		fmt.Println("文件读取完毕")
	// 		break
	// 	}
	// 	if err != nil {

	// 		panic(err)

	// 	}
	// 	fileStr += str
	// }

	// fmt.Println(fileStr)
	//2.读取文件-3
	// fileStr,_ := os.ReadFile(file.Name())
	// fmt.Println(string(fileStr))


	//3.写入文件(方法一)
	//filepath.WriteString("直接写入字符串\t\n")
	//filePath.Write([]byte(strSlice[0]))

	//O_WRONLY:只写模式
	//O_CREATE:如果文件不存在，则创建
	//O_RDONLY:只读模式
	//O_RDWR:读写模式
	//O_TRUNC:如果文件存在，清空文件内容
	//O_APPEND:如果文件存在，在文件末尾追加内容
	//0666:文件权限，读写权限
	//0777:目录权限，读写执行权限

	filePath,err :=  os.OpenFile("./data/text1.txt",os.O_WRONLY|os.O_CREATE|os.O_APPEND,0666)
	
	if err != nil {
		fmt.Println("读取文件失败",err)
		return
	}
	defer filePath.Close()
	// file,err := os.OpenFile("./data/text.txt",os.O_RDONLY,0666)
	// if err != nil {
	// 	fmt.Println("读取文件失败",err)	
	// 	return
	// }
	// defer file.Close()
	// reader := bufio.NewReader(file)
	// var fileStr string
	// for {
	// 	str, err := reader.ReadString('\n')
	// 	if err == io.EOF {
	// 		fileStr += str
	// 		fmt.Println("文件读取完毕")
	// 		break
	// 	}
	// 	if err != nil {

	// 		panic(err)

	// 	}
	// 	fileStr += str
	// }

	// //写入文件
    // result,err := filePath.WriteString(fileStr)
	// if err != nil {
	// 	fmt.Println("写入文件失败",err)
	// 	return
	// }
	// fmt.Println("写入文件成功",result)

	//4.写入文件(方法二)
	//通过bufio写入文件

	/* 
	//创建一个新的bufio.Writer
	writer := bufio.NewWriter(filePath)
	//写入字符串
	writer.WriteString("通过bufio写入文件\t\n")
	//刷新缓冲区，确保所有数据都写入文件
	writer.Flush()
	*/
	// writer := bufio.NewWriter(filePath)
	// writer.WriteString("通过bufio写入文件\t\n")
	// //刷新缓冲区，确保所有数据都写入文件
	// writer.Flush()


	//5.写入文件(方法三)
	//通过os写入文件
	err = os.WriteFile("./data/text2.txt",[]byte("通过ioutil写入文件\t\n"),0666)
	if err != nil {
		fmt.Println("写入文件失败",err)
		return
	}
	fmt.Println("写入文件成功")


}
