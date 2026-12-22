package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
	Tasks    []Task `json:"tasks"`
	NextId   int64  `json:"next_id"`
	FilePath string `json:"-"`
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

func loadTasks(cmd *cobra.Command, args []string) {
	file := getTaskFilePath()

	taskManager = &TaskManager{
		Tasks:    make([]Task, 0),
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

	taskManager.Tasks = append(taskManager.Tasks, task)
	taskManager.NextId++

	fmt.Printf("Added task #%d: %s - %s\n", task.Id, task.Title, task.Content)
}

func removeTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Could not remove task: %s\n", err)
		return
	}

	for i, t := range taskManager.Tasks {
		if t.Id == int64(id) {
			taskManager.Tasks = append(taskManager.Tasks[:i], taskManager.Tasks[i+1:]...)
			fmt.Println("Removed task: ", t.Id)
			return
		}
	}

	fmt.Println("Could not remove task with id ", id, ": task not found")
}

func completeTask(cmd *cobra.Command, args []string) {
	id, err := strconv.Atoi(args[0])
	if err != nil {
		fmt.Printf("Could not complete task: %s\n", err)
		return
	}

	for i, _ := range taskManager.Tasks {
		if taskManager.Tasks[i].Id == int64(id) {
			taskManager.Tasks[i].Done = true
			taskManager.Tasks[i].DoneAt = time.Now()

			fmt.Println("Completed task with id", id)
			return
		}
	}

	fmt.Println("Could not complete task with id", id, ": task not found")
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
