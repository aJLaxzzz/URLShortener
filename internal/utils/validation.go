package utils

import (
	"regexp"
	"strings"
)

func IsValidURL(rawURL string) bool {
	rawURL = strings.TrimSpace(rawURL)

	if rawURL == "" {
		return false
	}

	urlRegex := regexp.MustCompile(`^https?:\/\/(?:www\.)?[-a-zA-Z0-9@:%._\+~#=]{1,256}\.[a-zA-Z0-9()]{1,6}\b(?:[-a-zA-Z0-9()@:%_\+.~#?&\/=]*)$`)

	return urlRegex.MatchString(rawURL)
}
