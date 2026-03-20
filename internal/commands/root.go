// Package commands wires together all CLI subcommands for devtool.
package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devtool",
	Short: "devtool – a multi-purpose developer utility",
	Long: `devtool is a complex CLI application that bundles several handy
developer utilities into a single binary:

  info    – display runtime and system information
  gen     – generate random passwords, UUIDs, and byte sequences
  hash    – compute SHA-256 / MD5 digests
  encode  – base64 and hex encode / decode
  time    – display the current time in various formats and timezones

Run 'devtool <command> --help' for details on each subcommand.`,
	Version: "1.0.0",
}

// Execute runs the root command and exits on error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(genCmd)
	rootCmd.AddCommand(hashCmd)
	rootCmd.AddCommand(encodeCmd)
	rootCmd.AddCommand(timeCmd)
}
