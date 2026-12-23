package cli

import (
	"fmt"
	"strconv"
	"time"

	"github.com/snehmatic/mindloop/db"
	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/core/task"
	"github.com/snehmatic/mindloop/internal/nlp"
	"github.com/snehmatic/mindloop/internal/utils"
	"github.com/snehmatic/mindloop/models"
	"github.com/spf13/cobra"
)

var taskCmd = &cobra.Command{
	Use:   "task",
	Short: "Manage tasks and sub-tasks",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		config.ValidateUserConfig(cmd)
	},
}

var taskAddCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		title := args[0]
		intentIDStr, _ := cmd.Flags().GetString("intent-id")
		focusIDStr, _ := cmd.Flags().GetString("focus-id")
		dueStr, _ := cmd.Flags().GetString("due")

		dueDate, err := nlp.ParseDueDate(dueStr)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Invalid --due date: %v", err))
			return
		}

		var intentID *uint
		if intentIDStr != "" {
			id, err := strconv.ParseUint(intentIDStr, 10, 32)
			if err == nil {
				uid := uint(id)
				intentID = &uid
			}
		}

		var focusID *uint
		if focusIDStr != "" {
			id, err := strconv.ParseUint(focusIDStr, 10, 32)
			if err == nil {
				uid := uint(id)
				focusID = &uid
			}
		}

		appConfig := config.GetConfig()
		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		t, err := svc.CreateTaskWithDueDate(title, intentID, focusID, dueDate)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Failed to create task: %v", err))
			return
		}

		if t.DueDate != nil {
			utils.PrintSuccessln(fmt.Sprintf("Created task '%s' (ID: %d, Due: %s)", t.Title, t.ID, t.DueDate.Format("2006-01-02")))
		} else {
			utils.PrintSuccessln(fmt.Sprintf("Created task '%s' (ID: %d)", t.Title, t.ID))
		}
	},
}

var taskCompleteCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Complete a task",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			utils.PrintErrorln("Invalid task ID")
			return
		}

		appConfig := config.GetConfig()
		uc := config.GetUserConfig()

		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		_, err = svc.CompleteTask(uint(id), uc.PointsConfig.Task)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Failed to complete task: %v", err))
			return
		}

		utils.PrintSuccessln(fmt.Sprintf("Task %d marked as completed", id))
	},
}

var taskDueCmd = &cobra.Command{
	Use:     "due [id] [date]",
	Short:   "Set or clear a task's due date",
	Example: `mindloop task due 12 2026-12-31`,
	Args:    cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			utils.PrintErrorln("Invalid task ID")
			return
		}
		clearDue, _ := cmd.Flags().GetBool("clear")

		var dueDate *time.Time
		if !clearDue {
			if len(args) < 2 {
				utils.PrintWarnln("Provide a due date (YYYY-MM-DD or natural language) or pass --clear.")
				return
			}
			dueDate, err = nlp.ParseDueDate(args[1])
			if err != nil {
				utils.PrintErrorln(fmt.Sprintf("Invalid due date: %v", err))
				return
			}
		}

		appConfig := config.GetConfig()
		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		t, err := svc.UpdateTaskDueDate(uint(id), dueDate)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Failed to update due date: %v", err))
			return
		}

		if t.DueDate != nil {
			utils.PrintSuccessln(fmt.Sprintf("Updated due date for task %d to %s", t.ID, t.DueDate.Format("2006-01-02")))
		} else {
			utils.PrintSuccessln(fmt.Sprintf("Cleared due date for task %d", t.ID))
		}
	},
}

var taskListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tasks",
	Run: func(cmd *cobra.Command, args []string) {
		overdueOnly, _ := cmd.Flags().GetBool("overdue")
		dueTodayOnly, _ := cmd.Flags().GetBool("due-today")
		hasDueOnly, _ := cmd.Flags().GetBool("has-due")

		appConfig := config.GetConfig()
		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		tasks, err := svc.ListTasks()
		if err != nil {
			utils.PrintErrorln("Failed to list tasks")
			return
		}

		now := time.Now()
		todayStr := now.Format("2006-01-02")
		for _, t := range tasks {
			isOverdue := models.IsDateOverdue(t.DueDate, t.Status == models.StatusCompleted, now)
			dueStr := ""
			if t.DueDate != nil {
				dueStr = t.DueDate.Format("2006-01-02")
			}
			if overdueOnly && !isOverdue {
				continue
			}
			if dueTodayOnly && dueStr != todayStr {
				continue
			}
			if hasDueOnly && t.DueDate == nil {
				continue
			}

			dueLabel := ""
			if dueStr != "" {
				dueLabel = fmt.Sprintf(", Due: %s", dueStr)
				if isOverdue {
					dueLabel += " [OVERDUE]"
				}
			}
			fmt.Printf("[%d] %s (Status: %s%s)\n", t.ID, t.Title, t.Status, dueLabel)
			for _, st := range t.SubTasks {
				fmt.Printf("  - [%d] %s (%s)\n", st.ID, st.Title, st.Status)
			}
		}
	},
}

var subtaskCmd = &cobra.Command{
	Use:   "subtask",
	Short: "Manage subtasks",
}

var subtaskAddCmd = &cobra.Command{
	Use:   "add [task-id] [title]",
	Short: "Add a subtask to a task",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		taskID, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			utils.PrintErrorln("Invalid task ID")
			return
		}
		title := args[1]

		appConfig := config.GetConfig()
		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		st, err := svc.AddSubTask(uint(taskID), title)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Failed to add subtask: %v", err))
			return
		}

		utils.PrintSuccessln(fmt.Sprintf("Added subtask '%s' (ID: %d) to task %d", st.Title, st.ID, taskID))
	},
}

var subtaskCompleteCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Complete a subtask",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.ParseUint(args[0], 10, 32)
		if err != nil {
			utils.PrintErrorln("Invalid subtask ID")
			return
		}

		appConfig := config.GetConfig()
		uc := config.GetUserConfig()

		database, err := db.ConnectToDb(*appConfig)
		if err != nil {
			utils.PrintErrorln("Failed to connect to database")
			return
		}

		svc := task.NewService(task.NewSQLRepository(database))
		_, err = svc.CompleteSubTask(uint(id), uc.PointsConfig.SubTask)
		if err != nil {
			utils.PrintErrorln(fmt.Sprintf("Failed to complete subtask: %v", err))
			return
		}

		utils.PrintSuccessln(fmt.Sprintf("Subtask %d marked as completed", id))
	},
}

func init() {
	rootCmd.AddCommand(taskCmd)
	taskCmd.AddCommand(taskAddCmd)
	taskCmd.AddCommand(taskDueCmd)
	taskCmd.AddCommand(taskCompleteCmd)
	taskCmd.AddCommand(taskListCmd)
	taskCmd.AddCommand(subtaskCmd)
	subtaskCmd.AddCommand(subtaskAddCmd)
	subtaskCmd.AddCommand(subtaskCompleteCmd)

	taskAddCmd.Flags().String("intent-id", "", "ID of the linked intent")
	taskAddCmd.Flags().String("focus-id", "", "ID of the linked focus session")
	taskAddCmd.Flags().String("due", "", "Due date (YYYY-MM-DD or natural language like 'tomorrow')")
	taskDueCmd.Flags().Bool("clear", false, "Clear the due date")
	taskListCmd.Flags().Bool("overdue", false, "Show only overdue pending tasks")
	taskListCmd.Flags().Bool("due-today", false, "Show only tasks due today")
	taskListCmd.Flags().Bool("has-due", false, "Show only tasks with a due date")
}
