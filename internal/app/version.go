package app

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of Keycloak Benchmark",
	Long:  `All software has versions. This is Keycloak Benchmark's`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Keycloak Benchmark CLI v%s\n", rootCmd.Version)
		fmt.Printf("Go version: %s\n", runtime.Version())
		fmt.Printf("OS/Arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
