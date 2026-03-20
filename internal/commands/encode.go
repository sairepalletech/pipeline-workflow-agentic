package commands

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	encodeScheme string
	encodeDecode bool
	encodeInput  string
)

var encodeCmd = &cobra.Command{
	Use:   "encode",
	Short: "Base64 and hex encode / decode strings",
	Long: `Encode or decode a string using base64 (standard or URL-safe) or hex.

Schemes:
  base64     – standard base64 (RFC 4648 §4)
  base64url  – URL-safe base64 (RFC 4648 §5, no padding)
  hex        – lowercase hexadecimal

Examples:
  devtool encode --scheme base64    --input "hello world"
  devtool encode --scheme base64    --input "aGVsbG8gd29ybGQ=" --decode
  devtool encode --scheme base64url --input "hello world"
  devtool encode --scheme hex       --input "hello world"
  devtool encode --scheme hex       --input "68656c6c6f20776f726c64" --decode`,
	RunE: runEncode,
}

func init() {
	encodeCmd.Flags().StringVarP(&encodeScheme, "scheme", "s", "base64", "Encoding scheme: base64 | base64url | hex")
	encodeCmd.Flags().BoolVarP(&encodeDecode, "decode", "d", false, "Decode instead of encode")
	encodeCmd.Flags().StringVarP(&encodeInput, "input", "i", "", "String to encode/decode (required)")
	_ = encodeCmd.MarkFlagRequired("input")
}

func runEncode(_ *cobra.Command, _ []string) error {
	scheme := strings.ToLower(encodeScheme)

	var (
		result string
		err    error
	)

	if encodeDecode {
		result, err = decodeWith(scheme, encodeInput)
	} else {
		result, err = encodeWith(scheme, encodeInput)
	}
	if err != nil {
		return err
	}
	fmt.Println(result)
	return nil
}

func encodeWith(scheme, input string) (string, error) {
	switch scheme {
	case "base64":
		return base64.StdEncoding.EncodeToString([]byte(input)), nil
	case "base64url":
		return base64.RawURLEncoding.EncodeToString([]byte(input)), nil
	case "hex":
		return hex.EncodeToString([]byte(input)), nil
	default:
		return "", fmt.Errorf("unknown scheme %q; choose base64 | base64url | hex", scheme)
	}
}

func decodeWith(scheme, input string) (string, error) {
	switch scheme {
	case "base64":
		b, err := base64.StdEncoding.DecodeString(input)
		if err != nil {
			return "", fmt.Errorf("base64 decode: %w", err)
		}
		return string(b), nil
	case "base64url":
		b, err := base64.RawURLEncoding.DecodeString(input)
		if err != nil {
			return "", fmt.Errorf("base64url decode: %w", err)
		}
		return string(b), nil
	case "hex":
		b, err := hex.DecodeString(input)
		if err != nil {
			return "", fmt.Errorf("hex decode: %w", err)
		}
		return string(b), nil
	default:
		return "", fmt.Errorf("unknown scheme %q; choose base64 | base64url | hex", scheme)
	}
}
