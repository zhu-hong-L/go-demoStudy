package cli

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
	"todo-cli/pkg/manager"
	"todo-cli/pkg/models"
	"todo-cli/pkg/storage"
	"todo-cli/pkg/utils"

	"github.com/AlecAivazis/survey/v2"
	"github.com/urfave/cli/v2"
)

type App struct {
	taskManager *manager.TaskManager
}

func NewApp() *App {
	//创建存储
	jsonStorage := storage.NewJSONStorage("data/tasks.json")
	tm := manager.NewTaskManager(jsonStorage)
	return &App{
		taskManager: tm,
	}
}

func (a *App) Run() error {
	app := &cli.App{
		Name:     "todo-cli",
		Usage:    "A simple todo list manager",
		Version:  "1.0.0",
		Commands: a.getCommands(),
		Before:   a.beForeAction,
	}
	return app.Run(os.Args)
}

func (a *App) beForeAction(c *cli.Context) error {
	// 初始化任务管理器

	return nil
}

// getCommands 获取命令
func (a *App) getCommands() []*cli.Command {
	return []*cli.Command{
		{
			Name:    "add",
			Aliases: []string{"a"},
			Usage:   "添加新任务",
			UsageText: `todo add "任务内容"[选项]
			todo add -c "任务内容" -p high -d 2025-06-01`,
			Action:  a.AddTask,
			Flags: []cli.Flag{

				&cli.StringFlag{
					Name:    "content",
					Aliases: []string{"c"},
					Usage:   "任务内容",
				},
				&cli.StringFlag{
					Name:    "priority",
					Aliases: []string{"p"},
					Usage:   "任务优先级",
				},
				&cli.StringFlag{
					Name:    "deadline",
					Aliases: []string{"d"},
					Usage:   "任务截止日期(yyyy-mm-dd)",
				},
			},
		},
		{
			Name:    "find",
			Aliases: []string{"f"},
			Usage:   "查找任务",
			Action:  a.FindTaskById,
			Flags: []cli.Flag{
				&cli.StringFlag{
					Name:    "taskId",
					Aliases: []string{"c"},
					Usage:   "任务内容",
				},
			},
		},
		{
			Name:    "list",
			Aliases: []string{"ls"},
			Usage:   "列出任务",
			Action:  a.ListTasks,
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name: "all",

					Aliases: []string{"a"},

					Usage: "显示所有任务",
				},
				&cli.BoolFlag{
					Name:    "completed",
					Aliases: []string{"c"},
					Usage:   "只显示已完成的任务",
				},
				&cli.BoolFlag{
					Name:    "pending",
					Aliases: []string{"p"},
					Usage:   "只显示未完成的任务",
				},
				&cli.StringFlag{
					Name:    "sort",
					Aliases: []string{"s"},
					Value:   "id",
					Usage:   "排序方式(id,priority,deadline)",
				},
			},
		},
		{
			Name:    "complete",
			Aliases: []string{"c"},
			Usage:   "切换任务完成状态",
			Action:  a.ToggleTaskCompleted,
		},
		{
			Name:    "delete",
			Aliases: []string{"d"},
			Usage:   "删除任务",
			Action:  a.DeleteTask,
		},
		{
			Name:    "interaction",
			Aliases: []string{"i"},
			Usage:   "与任务进行交互",
			Action:  a.InteractionAdd,
		},
		{
			Name:    "search",
			Aliases: []string{"s"},
			Usage:   "搜索任务",
			Action:  a.SearchTask,
		},
	}
}

// AddTask 添加任务
func (a *App) AddTask(c *cli.Context) error {
	if c.NArg() == 0 {

		return a.InteractionAdd(c)

	}

	content := strings.TrimSpace(c.Args().First())
	if content == "" {
		return fmt.Errorf("任务内容不能为空")
	}
	if len(content) > 100 {
		return fmt.Errorf("任务内容不能超过100个字符")
	}
	priority := c.String("priority")
	deadlineStr := c.String("deadline")
	// 解析优先级
	var p models.Priority
	switch priority {
	case "high":
		p = models.High
	case "medium":
		p = models.Medium
	case "low":
		p = models.Low
	default:
		p = models.Medium
	}

	var deadline time.Time
	if deadlineStr != "" {
		parsedDeadline, err := utils.ParseDate(deadlineStr)
		if err != nil {
			return fmt.Errorf("无效的截止日期格式，请使用yyyy-mm-dd")
		}
		deadline = parsedDeadline
	}

	// 创建任务
	task := &models.Task{
		Content:   content,
		Priority:  p,
		Deadline:  deadline,
		Completed: false,
	}
	// 添加任务
	a.taskManager.AddTask(*task)
	return nil
}

// FindTask 查找任务
func (a *App) FindTaskById(c *cli.Context) error {
	id := c.String("taskId")
	if id == "" {
		return fmt.Errorf("任务ID不能为空")
	}
	taskId, err := utils.ParseTaskId(id)
	if err != nil {
		return fmt.Errorf("无效的任务ID格式")
	}
	task, err := a.taskManager.GetTaskById(taskId)
	if err != nil {
		return err
	}
	utils.DisplayTasks([]models.Task{*task}, true)
	
	return nil
}

// ListTasks 列出任务
func (a *App) ListTasks(c *cli.Context) error {
	var tasks models.TaskList

	switch {
	case c.Bool("all"):
		tasks = a.taskManager.ListTasks()
		fmt.Println("所有任务")
	case c.Bool("completed"):
		tasks = a.taskManager.GetCompletedTasks()
		fmt.Println("已完成任务")
	case c.Bool("pending"):
		tasks = a.taskManager.GetPendingTasks()
		fmt.Println("未完成任务")
	default:
		tasks = a.taskManager.ListTasks()
		fmt.Println("全部任务列表")
	}
	if len(tasks) == 0 {
		fmt.Println("当前没有任务")
		return nil
	}

	//排序
	sortBy := c.String("sort")
	a.sortTasks(tasks, sortBy)

	utils.DisplayTasks(tasks, false)
	//显示统计信息

	return nil
}


// ToggleTaskCompleted 切换任务完成状态
func (a *App) ToggleTaskCompleted(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("请输入任务ID")
	}
	taskId := c.Args().First()
	id, err := utils.ParseTaskId(taskId)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	//查找任务
	task, err := a.taskManager.GetTaskById(id)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	displayTask(task, err)
	// 切换任务完成状态
	err = a.taskManager.ToggleTaskCompleted(id)
	displayTask(task, err)

	if err != nil {
		return fmt.Errorf("切换任务完成状态失败：%v", err)
	}
	return nil
}

// DeleteTask 删除任务
func (a *App) DeleteTask(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("请输入任务ID")
	}
	taskId := c.Args().First()
	id, err := utils.ParseTaskId(taskId)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}

	//查找任务
	task, err := a.taskManager.GetTaskById(id)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	displayTask(task, err)
	// 删除任务
	err = a.taskManager.DeleteTask(id)
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	fmt.Printf("任务ID:%d已删除\n", id)
	return nil
}

// func displayTasks(tasks []models.Task) {
// 	if len(tasks) == 0 {
// 		fmt.Println("当前没有任务")
// 		return
// 	}
// 	for _, task := range tasks {
// 		status := "未完成"
// 		if task.Completed {
// 			status = "已完成"
// 		}
// 		fmt.Printf("ID:%d. 内容:%s, 优先级:%s,  状态:%s, 截止时间:%s\n",
// 			task.Id, task.Content, task.Priority, status, utils.FormatDate(task.Deadline))
// 	}
// }

func displayTask(task *models.Task, err error) {
	if err != nil {
		fmt.Printf("查看任务失败：%v\n", err)
		return
	}
	if task == nil {
		fmt.Println("未找到任务")
		return
	}
	status := "未完成"
	if task.Completed {
		status = "已完成"
	}
	fmt.Printf("ID:%d. 内容:%s, 优先级:%s,  状态:%s, 截止时间:%s\n",
		task.Id, task.Content, task.Priority, status, utils.FormatDate(task.Deadline))
}

// InteractionAdd 与任务进行交互
func (a *App) InteractionAdd(c *cli.Context) error {
	fmt.Println(utils.Cyan("与任务进行交互:"))
	fmt.Println(utils.Gray("请输入任务ID:"))
	fmt.Println()

	//问题定义
	questions := []*survey.Question{
		{
			Name: "content",
			Prompt: &survey.Input{
				Message: "任务内容",
			},
			Validate: survey.Required,
		},
		{
			Name: "priority",
			Prompt: &survey.Select{
				Message: "选择优先级",
				Options: []string{"高", "中", "低"},
				Default: "中",
				Help:    "高优先级会显示红色",
			},
		},
		{
			Name: "deadline",
			Prompt: &survey.Input{
				Message: "截止日期",
				Help:    "请输入截止日期，格式为yyyy-mm-dd",
			},
		},
	}

	// 回答定义
	answers := struct {
		Content  string `survey:"content"`
		Priority string `survey:"priority"`
		Deadline string `survey:"deadline"`
	}{}

	if err := survey.Ask(questions, &answers); err != nil {

		return cli.Exit("输入取消", 1)

	}
	//转换优先级
	var priority models.Priority
	switch answers.Priority {
	case "高":
		priority = models.High
	case "中":
		priority = models.Medium
	case "低":
		priority = models.Low
	default:
		priority = models.Medium
	}

	//转换截止时间
	var deadline time.Time
	if answers.Deadline != "" {
		if parsed, err := utils.ParseDate(answers.Deadline); err == nil {
			deadline = parsed
		}
	}

	task := models.Task{
		Content:   answers.Content,
		Priority:  priority,
		Deadline:  deadline,
		Completed: false,
	}
	//添加任务
	if err := a.taskManager.AddTask(task); err != nil {
		return cli.Exit(err.Error(), 1)
	}
	fmt.Printf("任务ID:%d已添加\n", task.Id)
	return nil
}

// SearchTask 搜索任务
func (a *App) SearchTask(c *cli.Context) error {
	fmt.Println(utils.Cyan("搜索任务:"))
	if c.NArg() == 0 {

		return fmt.Errorf("请输入搜索关键词")

	}
	fmt.Println()

	keyword := c.Args().First()
	allTasks := a.taskManager.ListTasks()
	var results []models.Task
	for _, task := range allTasks {
		if strings.Contains(strings.ToLower(task.Content), strings.ToLower(keyword)) {
			results = append(results, task)
		}
	}
	if len(results) == 0 {
		fmt.Printf("未找到包含关键词'%s'的任务\n", keyword)
		return nil
	}
	fmt.Printf("共找到%d个任务\n", len(results))
	utils.DisplayTasks(results, true)
	return nil
}

// sortTasks 排序任务
func (a *App) sortTasks(tasks []models.Task, sortBy string) {
	switch sortBy {
	case "id":
		sort.Slice(tasks, func(i, j int) bool {
			return tasks[i].Id < tasks[j].Id
		})
	case "priority":
		sort.Slice(tasks, func(i, j int) bool {
			priorityOrder := map[models.Priority]int{
				models.High: 3,
				models.Medium: 2,
				models.Low: 1,
			}
			return priorityOrder[tasks[i].Priority] > priorityOrder[tasks[j].Priority]
		})
	case "deadline":
		sort.Slice(tasks, func(i, j int) bool {
			if tasks[i].Deadline.IsZero(){
				return false
			}
			if tasks[j].Deadline.IsZero(){
				return true
			}
			return tasks[i].Deadline.Before(tasks[j].Deadline)
		})
	default:
		sort.Slice(tasks, func(i, j int) bool {
			return !tasks[i].Completed && tasks[j].Completed
		})
	}
}
