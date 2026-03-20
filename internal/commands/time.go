package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	timeFormat   string
	timeTimezone string
	timeAll      bool
	timeUnix     int64
)

var timeCmd = &cobra.Command{
	Use:   "time",
	Short: "Display the current time in various formats and timezones",
	Long: `Display the current time (or a given Unix timestamp) in different formats.

Built-in named formats:
  rfc3339    – 2006-01-02T15:04:05Z07:00 (default)
  rfc822     – 02 Jan 06 15:04 MST
  kitchen    – 3:04PM
  unix       – seconds since epoch
  unixnano   – nanoseconds since epoch
  date       – Mon Jan 2 2006
  datetime   – 2006-01-02 15:04:05
  custom     – use --format with a Go time layout

Examples:
  devtool time
  devtool time --tz "America/New_York"
  devtool time --named datetime --tz "Asia/Tokyo"
  devtool time --all
  devtool time --unix-timestamp 1700000000
  devtool time --named custom --format "Jan 02, 2006 3:04:05 PM"`,
	RunE: runTime,
}

var namedFormats = map[string]string{
	"rfc3339":  time.RFC3339,
	"rfc822":   time.RFC822,
	"kitchen":  time.Kitchen,
	"date":     "Mon Jan 2 2006",
	"datetime": "2006-01-02 15:04:05",
	"unix":     "_unix_",
	"unixnano": "_unixnano_",
	"custom":   "_custom_",
}

var namedFormatOrder = []string{
	"rfc3339", "rfc822", "kitchen", "date", "datetime", "unix", "unixnano",
}

var namedFormat string

func init() {
	timeCmd.Flags().StringVarP(&namedFormat, "named", "n", "rfc3339", "Named format: rfc3339 | rfc822 | kitchen | date | datetime | unix | unixnano | custom")
	timeCmd.Flags().StringVarP(&timeFormat, "format", "f", "", "Custom Go time layout (used when --named=custom)")
	timeCmd.Flags().StringVarP(&timeTimezone, "tz", "z", "UTC", "Timezone name (e.g. America/New_York, Asia/Tokyo, Local)")
	timeCmd.Flags().BoolVarP(&timeAll, "all", "a", false, "Print the time in all built-in named formats")
	timeCmd.Flags().Int64VarP(&timeUnix, "unix-timestamp", "u", 0, "Use this Unix timestamp instead of now (0 = now)")
}

func runTime(_ *cobra.Command, _ []string) error {
	loc, err := time.LoadLocation(timeTimezone)
	if err != nil {
		return fmt.Errorf("unknown timezone %q: %w", timeTimezone, err)
	}

	var t time.Time
	if timeUnix != 0 {
		t = time.Unix(timeUnix, 0).In(loc)
	} else {
		t = time.Now().In(loc)
	}

	if timeAll {
		maxLen := 0
		for _, k := range namedFormatOrder {
			if len(k) > maxLen {
				maxLen = len(k)
			}
		}
		for _, k := range namedFormatOrder {
			val := formatTime(t, k, "")
			fmt.Printf("%-*s  %s\n", maxLen, k, val)
		}
		return nil
	}

	name := strings.ToLower(namedFormat)
	if _, ok := namedFormats[name]; !ok {
		return fmt.Errorf("unknown named format %q; choose rfc3339 | rfc822 | kitchen | date | datetime | unix | unixnano | custom", name)
	}
	if name == "custom" && timeFormat == "" {
		return fmt.Errorf("--format is required when --named=custom")
	}

	fmt.Println(formatTime(t, name, timeFormat))
	return nil
}

func formatTime(t time.Time, name, customFmt string) string {
	switch name {
	case "unix":
		return fmt.Sprintf("%d", t.Unix())
	case "unixnano":
		return fmt.Sprintf("%d", t.UnixNano())
	case "custom":
		return t.Format(customFmt)
	default:
		layout, ok := namedFormats[name]
		if !ok {
			return t.Format(time.RFC3339)
		}
		return t.Format(layout)
	}
}
