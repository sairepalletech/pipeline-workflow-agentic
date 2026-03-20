package commands

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var infoVerbose bool

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display runtime and system information",
	Long: `Display Go runtime details and build information such as
OS, architecture, Go version, GOMAXPROCS and the number of CPUs.

Examples:
  devtool info
  devtool info --verbose`,
	RunE: runInfo,
}

func init() {
	infoCmd.Flags().BoolVarP(&infoVerbose, "verbose", "v", false, "Show additional runtime details")
}

func runInfo(_ *cobra.Command, _ []string) error {
	fmt.Printf("OS          : %s\n", runtime.GOOS)
	fmt.Printf("Arch        : %s\n", runtime.GOARCH)
	fmt.Printf("Go version  : %s\n", runtime.Version())
	fmt.Printf("CPUs        : %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS  : %d\n", runtime.GOMAXPROCS(0))
	fmt.Printf("Goroutines  : %d\n", runtime.NumGoroutine())

	if infoVerbose {
		fmt.Printf("Compiler    : %s\n", runtime.Compiler)
		fmt.Printf("CGO enabled : %v\n", cgoenabled())
	}
	return nil
}


