package article

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func (in *Input) Validate() map[string]string {
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)
	in.Category = strings.TrimSpace(in.Category)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))

	errs := map[string]string{}
	checkLength(errs, "title", in.Title, 20, 200)
	checkLength(errs, "content", in.Content, 200, 0)
	checkLength(errs, "category", in.Category, 3, 100)

	if len(in.Content) > 65535 { // TEXT column limit, in bytes
		errs["content"] = "content must be at most 65535 bytes"
	}

	switch in.Status {
	case "publish", "draft", "thrash":
	default:
		errs["status"] = "status must be publish, draft, or thrash"
	}
	return errs
}

func checkLength(errs map[string]string, field, value string, min, max int) {
	n := utf8.RuneCountInString(value)
	switch {
	case n == 0:
		errs[field] = field + " is required"
	case n < min:
		errs[field] = fmt.Sprintf("%s must be at least %d characters", field, min)
	case max > 0 && n > max:
		errs[field] = fmt.Sprintf("%s must be at most %d characters", field, max)
	}
}
