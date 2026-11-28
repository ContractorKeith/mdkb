package kb

import "strings"

func fenceLine(line string) bool {
	if strings.HasPrefix(line, "~~~") {
		return true
	}
	if !strings.HasPrefix(line, "```") {
		return false
	}
	return !strings.Contains(strings.TrimLeft(line, "`"), "`")
}
