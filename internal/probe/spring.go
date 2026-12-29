package probe

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	springValidationCount = regexp.MustCompile(`^Validation failed for argument \[\d+\] in .* with (\d+) errors?: `)
	springFieldError      = regexp.MustCompile(`Field error in object '[^']*' on field '([^']+)': .*?default message \[([^\]]*)\]\]`)
)

// SpringValidationFields reduces a Spring "Validation failed" message to its
// field errors, sorted: "interfaces[0].cost (must not be null), ...". The
// raw message lists them in no fixed order, and names the controller method
// and DTO by their obfuscated names, which differ between builds of one
// release. ok is false for any other message, or one whose field errors do
// not account for the count it states, which is then kept as it is.
func SpringValidationFields(msg string) (string, bool) {
	m := springValidationCount.FindStringSubmatch(msg)
	if m == nil {
		return "", false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return "", false
	}
	errs := springFieldError.FindAllStringSubmatch(msg, -1)
	if len(errs) != n {
		return "", false
	}
	out := make([]string, 0, n)
	for _, e := range errs {
		out = append(out, fmt.Sprintf("%s (%s)", e[1], e[2]))
	}
	slices.Sort(out)
	return strings.Join(out, ", "), true
}

// obfuscatedClass matches a controller class name, without an enum constant
// that follows it. The names change with every controller build.
var obfuscatedClass = regexp.MustCompile(`com\.ubnt(\.[A-Za-z]+)+\b`)

// HideObfuscatedClasses replaces every obfuscated class name in msg.
func HideObfuscatedClasses(msg string) string {
	return obfuscatedClass.ReplaceAllString(msg, "com.ubnt.*")
}
