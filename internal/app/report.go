package app

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/storage"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report [file]",
	Short: "Report on a past benchmark run",
	Long:  `Display a human-readable summary of a previously executed benchmark from its result file.`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		filePath := args[0]

		result, err := storage.Load(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading result file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Benchmark Report for: %s\n", filePath)
		fmt.Printf("Generated on: %s\n", result.Metadata.Timestamp.Format("2006-01-02 15:04:05 MST"))
		fmt.Printf("Target: %s\n", result.Metadata.TargetURL)
		fmt.Printf("Version: %s\n\n", result.Metadata.Version)

		fmt.Println("Configuration:")
		fmt.Printf("  Load Parameter: %d\n", result.Config.LoadParameter)
		fmt.Printf("  Concurrency:    %d\n", result.Config.Concurrency)
		fmt.Printf("  Request Rate:   %d req/s\n", result.Config.RequestRate)
		fmt.Printf("  Duration:       %v\n\n", result.Config.Duration)

		fmt.Println("Workload Summary:")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintf(w, "  Total Requests:\t%d\n", result.Summary.TotalRequests)
		fmt.Fprintf(w, "  Total Errors:\t%d\n", result.Summary.TotalErrors)
		fmt.Fprintf(w, "  RPS:\t%.2f\n", result.Summary.RPS)
		fmt.Fprintf(w, "  Latency Avg:\t%v\n", result.Summary.LatencyAvg)
		fmt.Fprintf(w, "  Latency P95:\t%v\n", result.Summary.LatencyP95)
		fmt.Fprintf(w, "  Latency P99:\t%v\n", result.Summary.LatencyP99)
		fmt.Fprintf(w, "  Latency Max:\t%v\n", result.Summary.LatencyMax)
		w.Flush()
		fmt.Println()

		fmt.Println("System Resource Summary:")
		w = tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintf(w, "  CPU Usage (Avg/Max):\t%.2f%% / %.2f%%\n", result.Summary.AvgCPUUsage, result.Summary.MaxCPUUsage)
		fmt.Fprintf(w, "  JVM Heap (Avg/Max):\t%.2f MB / %.2f MB\n", result.Summary.AvgJVMHeap/1024/1024, result.Summary.MaxJVMHeap/1024/1024)
		fmt.Fprintf(w, "  JVM Non-Heap (Avg/Max):\t%.2f MB / %.2f MB\n", result.Summary.AvgJVMNonHeap/1024/1024, result.Summary.MaxJVMNonHeap/1024/1024)
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)
}
