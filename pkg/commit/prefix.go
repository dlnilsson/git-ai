package commit

import (
	"regexp"
	"strings"
)

// ticketRe matches a Jira-style ticket key such as ZT-0 or ZT-36333.
var ticketRe = regexp.MustCompile(`[A-Za-z][A-Za-z0-9]*-[0-9]+`)

// ResolvePrefix fills the ticket in template (e.g. "[ZT-0]") from the first
// ticket with the same project key in branch (e.g. "ZT-36333-patch-1" gives
// "[ZT-36333]"). The template is returned unchanged when nothing matches.
func ResolvePrefix(template, branch string) string {
	loc := ticketRe.FindStringIndex(template)
	if loc == nil {
		return template
	}
	key, _, _ := strings.Cut(template[loc[0]:loc[1]], "-")
	branchRe := regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9])(` + regexp.QuoteMeta(key) + `-[0-9]+)`)
	m := branchRe.FindStringSubmatch(branch)
	if m == nil {
		return template
	}
	return template[:loc[0]] + strings.ToUpper(m[1]) + template[loc[1]:]
}

// ApplyPrefix prepends prefix and a space to the subject line of msg unless
// the subject already starts with it.
func ApplyPrefix(msg, prefix string) string {
	if prefix == "" || strings.HasPrefix(msg, prefix) {
		return msg
	}
	return prefix + " " + msg
}
