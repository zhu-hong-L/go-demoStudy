package utils

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"
	"todo-cli/pkg/models"
	"github.com/fatih/color"
)

var (
	Red     = color.New(color.FgRed).SprintFunc()     // 红色
	Green   = color.New(color.FgGreen).SprintFunc()   // 绿色
	Yellow  = color.New(color.FgYellow).SprintFunc()  // 黄色
	Blue    = color.New(color.FgBlue).SprintFunc()    // 蓝色
	White   = color.New(color.FgWhite).SprintFunc()   // 白色
	Black   = color.New(color.FgBlack).SprintFunc()   // 黑色
	Cyan    = color.New(color.FgCyan).SprintFunc()    // 青色
	Magenta = color.New(color.FgMagenta).SprintFunc() // 品红色
	Gray    = color.New(color.FgHiBlack).SprintFunc() // 灰色
)

// 任务状态图标
const (
	IconCompleted = "✔"
	IconPending   = "⏳"
	IconHigh      = "❗"
	IconMedium    = "❗"
	IconLow       = "❗"
	IconDelayed   = "⏰"
)

// Displays 以表格形式展示
func DisplayTasks(tasks []models.Task, showCompleted bool) {
	if len(tasks) == 0 {
		fmt.Println("没有任务")
		return
	}

	//创建表格写入器
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// 输出表头
	fmt.Fprintf(w, "%s\t %s\t %s\t %s\t %s\t %s\t \n",
		Cyan("ID"),
		Cyan("状态"), 
		Cyan("优先级"), 
		Cyan("内容"), 
		Cyan("截止日期"), 
		Cyan("创建日期"))
	fmt.Fprintf(w, "%s\t %s\t %s\t %s\t %s\t %s\t\n",
		"---",
		"---",	
		"---",
		"---",
		"---",
		"---",
	)
	for _,task := range tasks {
		status := IconPending + " " + Yellow("待完成")
		if task.Completed {
			status = IconCompleted + " " + Green("已完成")
		}

		//优先级显示
		var priority string
		switch task.Priority {
		case models.High:
			priority = IconHigh + " " + Red("高")
		case models.Medium:
			priority = IconMedium + " " + Yellow("中")
		case models.Low:
			priority = IconLow + " " + Gray("低")
		}

		//截止日期显示
		
		deadline := Gray("无")
		if !task.Deadline.IsZero() {

			deadline = FormatDate(task.Deadline)
		}
		
		
		fmt.Fprintf(w, "%s\t %s\t %s\t %s\t %s\t %s\t \n",
			Blue(fmt.Sprintf("%d",task.Id)),
			status,
			priority,
			truncateText(task.Content,40),
			deadline,
			task.CreateTime)
	}

	w.Flush()

	//显示统计信息
	DisplayStats(tasks)


}

// DisplayStats 显示任务统计信息
func DisplayStats(tasks []models.Task) {
	total:=len(tasks)
	if total == 0 {
		fmt.Println("没有任务")
		return
	}

	completed,highPriority,overdue := 0,0,0

	now := time.Now()

	for _,task := range tasks {
		if task.Completed {
			completed++
		}
		if task.Priority == models.High {
			highPriority++
		}
		if !task.Deadline.IsZero() && task.Deadline.Before(now) && !task.Completed {
			overdue++
		}
	}
	pending := total - completed
	fmt.Printf("\n%s",Cyan("统计："))
	fmt.Printf("总计：%d",total)
	fmt.Printf("已完成：%s",Green(completed))
	fmt.Printf("未完成：%s",Yellow(pending))
	if highPriority > 0 {

		fmt.Printf("高优先级：%s",Red(highPriority))

	}
	if overdue > 0 {
		fmt.Printf("逾期:%s",Red(overdue))
	}

	fmt.Printf("\n")
}
func truncateText(text string, maxLength int) string {
		if len(text) > maxLength {
			return text[:maxLength] + "..."
		}
		return text
}
