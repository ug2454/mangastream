package webctx

import "fmt"

// FmtSprintf wraps fmt.Sprintf for use in template.FuncMap.
func FmtSprintf(format string, a ...any) string {
	return fmt.Sprintf(format, a...)
}
