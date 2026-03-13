package app

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// rootCmd represents the base command when called without any subcommands
	rootCmd = &cobra.Command{
		Use:   "benchmark",
		Short: "Keycloak benchmarking tool",
		Long: `A CLI tool for benchmarking Keycloak performance.
It supports running load tests, reporting on past runs, and comparing results.`,
	}
)

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute(version, commit, date string) {
	// Setup version info
	rootCmd.Version = fmt.Sprintf("%s (%s) built at %s", version, commit, date)

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.
}
