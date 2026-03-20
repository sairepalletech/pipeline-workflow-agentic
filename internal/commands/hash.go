package commands

import (
	"crypto/md5"  //nolint:gosec // MD5 offered for legacy checksum purposes, not security
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var (
	hashAlgo   string
	hashFile   string
	hashInput  string
)

var hashCmd = &cobra.Command{
	Use:   "hash",
	Short: "Compute SHA-256, SHA-512, or MD5 digests",
	Long: `Compute a cryptographic digest for a string or file.

Supported algorithms:
  sha256  (default)
  sha512
  md5     (for legacy/checksum use only – not recommended for security)

Examples:
  devtool hash --input "hello world"
  devtool hash --input "hello world" --algo sha512
  devtool hash --file /etc/hostname
  devtool hash --file ./go.mod --algo md5`,
	RunE: runHash,
}

func init() {
	hashCmd.Flags().StringVarP(&hashAlgo, "algo", "a", "sha256", "Hash algorithm: sha256 | sha512 | md5")
	hashCmd.Flags().StringVarP(&hashInput, "input", "i", "", "String to hash")
	hashCmd.Flags().StringVarP(&hashFile, "file", "f", "", "File to hash")
}

func runHash(_ *cobra.Command, _ []string) error {
	if hashInput == "" && hashFile == "" {
		return fmt.Errorf("provide --input <string> or --file <path>")
	}
	if hashInput != "" && hashFile != "" {
		return fmt.Errorf("--input and --file are mutually exclusive")
	}

	var r io.Reader
	if hashInput != "" {
		r = strings.NewReader(hashInput)
	} else {
		f, err := os.Open(hashFile) //nolint:gosec // path provided by the user at runtime
		if err != nil {
			return fmt.Errorf("opening file: %w", err)
		}
		defer f.Close()
		r = f
	}

	digest, err := computeHash(hashAlgo, r)
	if err != nil {
		return err
	}

	label := hashInput
	if hashFile != "" {
		label = hashFile
	}
	fmt.Printf("%s  %s\n", digest, label)
	return nil
}

func computeHash(algo string, r io.Reader) (string, error) {
	switch strings.ToLower(algo) {
	case "sha256":
		h := sha256.New()
		if _, err := io.Copy(h, r); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	case "sha512":
		h := sha512.New()
		if _, err := io.Copy(h, r); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	case "md5":
		h := md5.New() //nolint:gosec // intentional legacy checksum use
		if _, err := io.Copy(h, r); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	default:
		return "", fmt.Errorf("unknown algorithm %q; choose sha256 | sha512 | md5", algo)
	}
}
