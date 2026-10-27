package logging

import "os"

func useColor(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	return enableTerminalColor(f) || os.Getenv("FORCE_COLOR") != ""
}
