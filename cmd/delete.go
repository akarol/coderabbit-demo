package cmd

import (
	"fmt"
	"strconv"

	"github.com/akarol/coderabbit-demo/internal/store"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a task by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		tasks, err := store.Load()
		if err != nil {
			return err
		}

		newTasks := []store.Task{}
		deleted := false

		for i, t := range tasks {
			if t.ID == id {
				// BUG: wrong slice indices — tasks[i:] includes the element
				// being deleted; should be tasks[i+1:]
				// This causes the deleted task to remain in the list
				newTasks = append(newTasks, tasks[i:]...)
				deleted = true
				break
			}
			newTasks = append(newTasks, t)
		}

		if !deleted {
			return fmt.Errorf("task #%d not found", id)
		}

		if err := store.Save(newTasks); err != nil {
			return err
		}

		fmt.Printf("Deleted task #%d\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
