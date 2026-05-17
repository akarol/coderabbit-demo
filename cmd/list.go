package cmd

import (
	"fmt"

	"github.com/akarol/coderabbit-demo/internal/store"
	"github.com/spf13/cobra"
)

var limit int

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := store.Load()
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		// BUG: no bounds check — panics if limit > len(tasks)
		if limit > 0 {
			tasks = tasks[:limit]
		}

		for _, t := range tasks {
			status := "[ ]"
			if t.Done {
				status = "[x]"
			}
			fmt.Printf("%s #%d - %s\n", status, t.ID, t.Title)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().IntVarP(&limit, "limit", "n", 0, "Limit number of tasks shown")
	rootCmd.AddCommand(listCmd)
}
