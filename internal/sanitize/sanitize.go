package sanitize

import "regexp"

var credentialURL = regexp.MustCompile(`(?i)(https?://)[^/@\s]+@`)

func Text(value string) string {
	return credentialURL.ReplaceAllString(value, `${1}***@`)
}
