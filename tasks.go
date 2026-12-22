package main

import (
	"encoding/json"
	"fmt"
	"go-tasks/utils"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type Task struct {
	Id        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    time.Time `json:"done_at"`
}

type TaskManager struct {
	Tasks    map[int64]Task `json:"tasks"`
	NextId   int64          `json:"next_id"`
	FilePath string         `json:"-"`
}

var (
	taskFile    string
	priority    string
	showAll     bool
	taskManager *TaskManager
)

// Commands
var rootCmd = &cobra.Command{
	Use:               "gt",
	Short:             "A task manager written in Go",
	PersistentPreRun:  loadTasks,
	PersistentPostRun: saveTasks,
}

var addTaskCmd = &cobra.Command{
	Use:   "add [title] [description]",
	Short: "Add a new task",
	Args:  cobra.ExactArgs(2),
	Run:   addTask,
}

var removeTaskCmd = &cobra.Command{
	Use:   "remove [id]",
	Short: "Remove a task with a given id",
	Args:  cobra.ExactArgs(1),
	Run:   removeTask,
}

var completeTaskCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Complete a task with a given id",
	Args:  cobra.ExactArgs(1),
	Run:   completeTask,
}

var listTasksCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Args:  cobra.NoArgs,
	Run:   listTasks,
}

// API
func init() {
	rootCmd.PersistentFlags().StringVar(&taskFile, "file", "", "task file (default is $HOME/.gotasks.json)")

	listTasksCmd.Flags().BoolVarP(&showAll, "all", "a", false, "show completed tasks too")

	rootCmd.AddCommand(addTaskCmd, removeTaskCmd, completeTaskCmd, listTasksCmd)

	setupConfig()
}

func setupConfig() {
	viper.SetConfigName("gotasks")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME")

	viper.SetDefault("file", filepath.Join(os.Getenv("HOME"), ".gotasks.json"))

	var err = viper.ReadInConfig()
	if err != nil {
		fmt.Printf("Unable to read config file: %s\n", err)
	}
}

func getTaskFilePath() string {
	if taskFile != "" {
		return taskFile
	}

	return viper.GetString("file")
}

func taskExists(id int64) bool {
	_, exists := taskManager.Tasks[id]

	return exists
}

func loadTasks(cmd *cobra.Command, args []string) {
	file := getTaskFilePath()

	taskManager = &TaskManager{
		Tasks:    make(map[int64]Task),
		NextId:   1,
		FilePath: file,
	}

	if data, err := os.ReadFile(file); err == nil {
		if unmarshalErr := json.Unmarshal(data, taskManager); unmarshalErr != nil {
			fmt.Printf("Error loading tasks: %s\n", unmarshalErr)
			return
		}
	}
}

func saveTasks(cmd *cobra.Command, args []string) {
	data, err := json.MarshalIndent(taskManager, "", " ")
	if err != nil {
		fmt.Printf("Error saving tasks: %s\n", err)
		return
	}

	writeErr := os.WriteFile(taskManager.FilePath, data, 0644)
	if writeErr != nil {
		fmt.Printf("Error writing tasks file: %s\n", writeErr)
		return
	}
}

func addTask(cmd *cobra.Command, args []string) {
	task := Task{
		Id:        taskManager.NextId,
		Title:     args[0],
		Content:   args[1],
		CreatedAt: time.Now(),
	}

	taskManager.Tasks[task.Id] = task
	taskManager.NextId++

	fmt.Printf("Added task #%d: %s - %s\n", task.Id, task.Title, task.Content)
}

func removeTask(cmd *cobra.Command, args []string) {
	id, err := utils.ParseInt64(args[0])
	if err != nil {
		fmt.Printf("Could not remove task: %s\n", err)
		return
	}

	if !taskExists(id) {
		fmt.Printf("Could not remove task with id %d: task not found", id)
		return
	}

	delete(taskManager.Tasks, int64(id))

	fmt.Printf("Task with id %d is now removed\n", id)
}

func completeTask(cmd *cobra.Command, args []string) {
	id, err := utils.ParseInt64(args[0])
	if err != nil {
		fmt.Printf("Could not complete task: %s\n", err)
		return
	}

	if !taskExists(id) {
		fmt.Printf("Could not complete task with id %d: task not found", id)
		return
	}

	if entry, ok := taskManager.Tasks[id]; ok {
		entry.Done = true
		entry.DoneAt = time.Now()

		taskManager.Tasks[id] = entry
	}

	fmt.Printf("Task with id %d is now completed\n", id)
}

func listTasks(cmd *cobra.Command, args []string) {
	if len(taskManager.Tasks) <= 0 {
		fmt.Println("No tasks found")
		return
	}

	for _, t := range taskManager.Tasks {
		doneStr := "TO DO"
		doneAtStr := "----"

		if t.Done {
			doneStr = "DONE"
			doneAtStr = t.DoneAt.String()
		}

		fmt.Printf("[%d] [%s] [%s] [%s] [%s] [%s]\n", t.Id, t.Title, t.Content, t.CreatedAt, doneStr, doneAtStr)
	}
}
