package cmd

import (
	"fmt"
	"strconv"

	"github.com/akarol/coderabbit-demo/internal/store"
	"github.com/spf13/cobra"
)

var completeCmd = &cobra.Command{
	Use:   "complete [id]",
	Short: "Mark a task as complete",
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

		found := false
		for i := range tasks {
			// BUG: uses == on int ID, but NextID can generate duplicates after
			// deletions, so this may mark the wrong task in edge cases
			if tasks[i].ID == id {
				tasks[i].Done = true
				found = true
				// BUG: no break — continues iterating and could mark multiple
				// tasks if duplicate IDs exist in the file
			}
		}

		if !found {
			// BUG: returns nil instead of an error — silent failure,
			// user gets no feedback that the ID didn't exist
			fmt.Printf("Task #%d not found\n", id)
			return nil
		}

		if err := store.Save(tasks); err != nil {
			return err
		}

		fmt.Printf("Task #%d marked as complete\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
