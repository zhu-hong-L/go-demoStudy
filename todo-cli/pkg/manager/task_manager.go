package manager
import(
	"fmt"
	"todo-cli/pkg/storage"
	"todo-cli/pkg/models"

)


//TaskManager 任务管理器,集成存储功能
type TaskManager struct {
	tasks models.TaskList
	storage storage.Storage
}


//NewTaskManager 创建一个新的任务管理器
func NewTaskManager(storage storage.Storage ) *TaskManager {
	//加载数据
	tasks,err := storage.Load()
	if err != nil {
		fmt.Printf("加载数据失败：%v\n", err)
		tasks = []models.Task{}
	
	}
	return &TaskManager{
		tasks:    tasks,
		storage: storage,
	}
}

//Save 保存数据到文件
func (tm *TaskManager) Save() error {

	return tm.storage.Save(tm.tasks)

}

//AddTask 添加任务
func (tm *TaskManager) AddTask(task models.Task) error {

	tm.tasks.Add(task)
	return tm.Save()
}

//ListTasks 列出所有任务
func (tm *TaskManager) ListTasks() []models.Task {
	return tm.tasks.FindALL()
}

//DeleteTask 删除任务
func (tm *TaskManager) DeleteTask(id int) error {
	if err := tm.tasks.DeleteById(id); err != nil {
		return err
	}
	return tm.Save()
}

//ToggleTaskCompleted 切换任务完成状态
func (tm *TaskManager) ToggleTaskCompleted(id int) error {
	task, err := tm.tasks.FindById(id)
	if err != nil {
		return err
	}
	task.Completed = !task.Completed
	return tm.Save()
}

//查看未完成的任务
func (tm *TaskManager) GetPendingTasks () []models.Task {
	return tm.tasks.FilterByCompleted(false)
}

//查看已完成的任务
func (tm *TaskManager) GetCompletedTasks () []models.Task {
	return tm.tasks.FilterByCompleted(true)
}
//FilterTasks 过滤任务
func (tm *TaskManager) FilterTasks(completed *bool, priority *models.Priority) []models.Task {
	var result models.TaskList
	if completed != nil {
		result = tm.tasks.FilterByCompleted(*completed)
	}
	if priority != nil {
		result = tm.tasks.FilterByPriority(*priority)
	}
	return result
}

//根据id查看任务
func (tm *TaskManager) GetTaskById(id int) (*models.Task,error) {
	return tm.tasks.FindById(id)
}

