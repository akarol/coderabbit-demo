package cmd

import (
	"fmt"
	"time"

	"github.com/akarol/coderabbit-demo/internal/store"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [title]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]

		// BUG: no validation — empty string or whitespace-only title is accepted
		// if the user passes '   ' as an argument it gets stored as a valid task

		tasks, err := store.Load()
		if err != nil {
			return err
		}

		task := store.Task{
			ID:        store.NextID(tasks),
			Title:     title,
			Done:      false,
			CreatedAt: time.Now(),
		}

		tasks = append(tasks, task)

		if err := store.Save(tasks); err != nil {
			return err
		}

		fmt.Printf("Added task #%d: %s\n", task.ID, task.Title)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
