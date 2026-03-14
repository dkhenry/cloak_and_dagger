package app

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/keycloak-benchmark/keycloak-benchmark/internal/storage"
	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:   "compare [file1] [file2]",
	Short: "Compare two benchmark runs",
	Long:  `Compare two benchmark result files and display the delta calculations for latency, throughput, CPU, and memory usage.`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		res1, err := storage.Load(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading first result file: %v\n", err)
			os.Exit(1)
		}

		res2, err := storage.Load(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading second result file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Comparing Benchmark Runs:\n")
		fmt.Printf("  Run A: %s (Target: %s)\n", args[0], res1.Metadata.TargetURL)
		fmt.Printf("  Run B: %s (Target: %s)\n\n", args[1], res2.Metadata.TargetURL)

		fmt.Println("Workload Comparison:")
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "  Metric\tRun A\tRun B\tDelta")

		printDelta(w, "Total Requests", float64(res1.Summary.TotalRequests), float64(res2.Summary.TotalRequests), "")
		printDelta(w, "RPS", res1.Summary.RPS, res2.Summary.RPS, "req/s")
		printDurationDelta(w, "Latency Avg", res1.Summary.LatencyAvg, res2.Summary.LatencyAvg)
		printDurationDelta(w, "Latency P95", res1.Summary.LatencyP95, res2.Summary.LatencyP95)
		printDurationDelta(w, "Latency P99", res1.Summary.LatencyP99, res2.Summary.LatencyP99)
		w.Flush()
		fmt.Println()

		fmt.Println("System Resource Comparison:")
		w = tabwriter.NewWriter(os.Stdout, 0, 0, 4, ' ', 0)
		fmt.Fprintln(w, "  Metric\tRun A\tRun B\tDelta")

		printDelta(w, "Avg CPU Usage", res1.Summary.AvgCPUUsage, res2.Summary.AvgCPUUsage, "%")
		printDelta(w, "Max CPU Usage", res1.Summary.MaxCPUUsage, res2.Summary.MaxCPUUsage, "%")
		printDelta(w, "Avg JVM Heap (MB)", res1.Summary.AvgJVMHeap/1024/1024, res2.Summary.AvgJVMHeap/1024/1024, "MB")
		printDelta(w, "Avg JVM Non-Heap (MB)", res1.Summary.AvgJVMNonHeap/1024/1024, res2.Summary.AvgJVMNonHeap/1024/1024, "MB")
		w.Flush()
	},
}

func printDelta(w *tabwriter.Writer, name string, val1, val2 float64, unit string) {
	delta := val2 - val1
	var pctStr string
	if val1 != 0 {
		pct := (delta / val1) * 100
		pctStr = fmt.Sprintf("(%+.2f%%)", pct)
	} else {
		pctStr = "(N/A)"
	}

	unitStr := ""
	if unit != "" {
		unitStr = " " + unit
	}

	fmt.Fprintf(w, "  %s\t%.2f%s\t%.2f%s\t%+.2f%s %s\n", name, val1, unitStr, val2, unitStr, delta, unitStr, pctStr)
}

func printDurationDelta(w *tabwriter.Writer, name string, val1, val2 time.Duration) {
	delta := val2 - val1
	var pctStr string
	if val1 != 0 {
		pct := (float64(delta) / float64(val1)) * 100
		pctStr = fmt.Sprintf("(%+.2f%%)", pct)
	} else {
		pctStr = "(N/A)"
	}

	fmt.Fprintf(w, "  %s\t%v\t%v\t%+v %s\n", name, val1, val2, delta, pctStr)
}

func init() {
	rootCmd.AddCommand(compareCmd)
}
