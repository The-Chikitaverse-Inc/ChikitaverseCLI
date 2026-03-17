package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{}	

func Run() {
  fmt.Println("Chikita is weighing...")
  rootCmd.Execute()
}