package vpc

import "strings"

func sanitize(s string) string {
	r := strings.NewReplacer("/", "-", ".", "-", ":", "-", " ", "-")
	return r.Replace(s)
}
