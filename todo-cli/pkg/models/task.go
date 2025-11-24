package models

import (
	"fmt"
	"time"
)

type Priority string
const (
	High Priority = "high"

	Medium Priority = "medium"

	Low Priority = "low"
) 

type Task struct {
	Id         int       `json:"id"`
	Content    string    `json:"content"`
	Priority   Priority  `json:"priority"`
	Deadline   time.Time `json:"deadline"`
	Completed  bool      `json:"completed"`
	CreateTime string    `json:"create_time"`
}

type TaskList []Task


// 添加任务
func (tl *TaskList) Add(task Task) {
	task.Id = len(*tl) + 1
	task.CreateTime = time.Now().Format("2006-01-02 15:04:05")
	*tl = append(*tl, task)
}

//查找所有任务
func (tl TaskList) FindALL() []Task {
	return tl
}

//根据Id查找任务
func (tl TaskList) FindById(id int) (*Task, error) {
	for i, task := range tl {
		if task.Id == id {
			return &tl[i], nil
		}
		
	}
	return nil, fmt.Errorf("未找到id为%d的任务",id)
}

//根据Id删除任务
func (tl *TaskList) DeleteById(id int) error {
	for i, task := range *tl {
		if task.Id == id {
			*tl = append((*tl)[:i], (*tl)[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到id为%d的任务",id)
}

//实现状态切换
func (tl *TaskList) ToggleCompleted(id int) error {
	task,err := tl.FindById(id)
	if err != nil {
		return err
	}
	task.Completed = !task.Completed
	return nil
}

//根据这个完成状态来过滤任务
func (tl TaskList) FilterByCompleted(completed bool) TaskList {
	var result TaskList
	for _, task := range tl {
		if task.Completed == completed {
			result = append(result, task)
		}
	}
	return result
}
//根据优先级来过滤任务
func (tl TaskList) FilterByPriority(priority Priority) TaskList {
	var result TaskList
	for _, task := range tl {
		if task.Priority == priority {
			result = append(result, task)
		}
	}
	return result
}
