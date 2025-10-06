package bible

import (
	"fmt"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display information about the Bible translation",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Bible Translation Information:")
		fmt.Printf("  Name:      %s\n", meta.Name)
		fmt.Printf("  Short Name: %s\n", meta.ShortName)
		fmt.Printf("  Copyright: %s\n", meta.Copyright)
	},
}

func init() {
	rootCmd.AddCommand(infoCmd)
}

