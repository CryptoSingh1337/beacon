//go:build !windows

package logging

import "os"

func enableTerminalColor(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
