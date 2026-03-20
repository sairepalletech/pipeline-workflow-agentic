package commands

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/spf13/cobra"
)

var (
	genType   string
	genLength int
	genCount  int
)

var genCmd = &cobra.Command{
	Use:   "gen",
	Short: "Generate random passwords, UUIDs, or byte sequences",
	Long: `Generate cryptographically secure random data.

Supported types:
  password  – printable ASCII password (default length 20)
  uuid      – RFC-4122 v4 UUID
  hex       – random hex string (default length 32 characters = 16 bytes)
  bytes     – raw random bytes printed as hex (default length 16 bytes)

Examples:
  devtool gen --type password --length 32
  devtool gen --type uuid --count 5
  devtool gen --type hex --length 64`,
	RunE: runGen,
}

func init() {
	genCmd.Flags().StringVarP(&genType, "type", "t", "password", "Type of random data: password | uuid | hex | bytes")
	genCmd.Flags().IntVarP(&genLength, "length", "l", 20, "Length of output (chars for password/hex, bytes for bytes)")
	genCmd.Flags().IntVarP(&genCount, "count", "c", 1, "Number of values to generate")
}

func runGen(_ *cobra.Command, _ []string) error {
	for i := 0; i < genCount; i++ {
		var (
			out string
			err error
		)
		switch strings.ToLower(genType) {
		case "password":
			out, err = randomPassword(genLength)
		case "uuid":
			out, err = randomUUID()
		case "hex":
			out, err = randomHex(genLength)
		case "bytes":
			out, err = randomBytes(genLength)
		default:
			return fmt.Errorf("unknown type %q; choose password | uuid | hex | bytes", genType)
		}
		if err != nil {
			return fmt.Errorf("generation failed: %w", err)
		}
		fmt.Println(out)
	}
	return nil
}

const passwordChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{}|;:,.<>?"

func randomPassword(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	result := make([]byte, length)
	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordChars))))
		if err != nil {
			return "", err
		}
		result[i] = passwordChars[n.Int64()]
	}
	return string(result), nil
}

func randomUUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// Set version 4 and variant bits (RFC 4122).
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func randomHex(chars int) (string, error) {
	if chars <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	// each byte becomes 2 hex chars
	byteLen := (chars + 1) / 2
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b)[:chars], nil
}

func randomBytes(byteLen int) (string, error) {
	if byteLen <= 0 {
		return "", fmt.Errorf("length must be greater than 0")
	}
	b := make([]byte, byteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
