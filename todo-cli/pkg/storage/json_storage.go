package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"todo-cli/pkg/models"
)

type JSONStorage struct {
	filePath string
}

// NewJSONStorage 创建一个新的JSONStorage实例
func NewJSONStorage(filePath string) Storage {
	//确保目录存在
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		//打印错误信息
		fmt.Printf("创建目录失败:%v\n", err)
	}
	return &JSONStorage{filePath: filePath}
}

// Save 保存数据到文件
func (js *JSONStorage) Save(tasks []models.Task) error {
	//将数据写入文件
	file,err := os.Create(js.filePath)
	if err != nil {
		return fmt.Errorf("创建文件失败:%v", err)
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tasks); err != nil {
		return fmt.Errorf("编码数据失败:%v", err)
	}
	return nil
}

// Load 从文件加载数据
func (js *JSONStorage) Load() ([]models.Task, error) {
	//检查文件是否存在
	if _, err := os.Stat(js.filePath); os.IsNotExist(err) {
		return []models.Task{}, nil
	}
	
	//从文件读取数据
	file, err := os.Open(js.filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败:%v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	var tasks []models.Task
	if err := decoder.Decode(&tasks); err != nil {
		return nil, fmt.Errorf("解码数据失败:%v", err)
	}
	return tasks, nil
}