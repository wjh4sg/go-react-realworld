package support

import (
	"fmt"
	"regexp"
	"strings"
)

var nonSlugChar = regexp.MustCompile(`[^a-z0-9]+`)

func Slugify(input string) string {
	slug := strings.ToLower(strings.TrimSpace(input))
	slug = nonSlugChar.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return "article"
	}
	return slug
}

func WithSlugSuffix(base string, suffix int) string {
	if suffix <= 0 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, suffix)
}
