package str

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/internal/textcheck"
)

// UUIDMax is the version to pass to [IsUUID] to accept only the max UUID,
// FFFFFFFF-FFFF-FFFF-FFFF-FFFFFFFFFFFF, whose version bits are all set.
// Version 0 accepts only the nil UUID.
const UUIDMax = 15

// IsASCII reports whether s contains only 7-bit ASCII characters. An empty
// string is ASCII.
func IsASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}

	return true
}

// IsJSON reports whether s is one valid JSON value nested at most 511 levels
// deep, such as `{"first": "John"}` or `1`. An empty string is not JSON. It
// gives the same answer as the rule.JSON validation rule for a string.
func IsJSON(s string) bool {
	return textcheck.JSON(s)
}

// IsURL reports whether s is a URL with a valid host. With no schemes, any
// scheme in the IANA registry is accepted, as Laravel does; otherwise the
// scheme must be one of those listed, compared without case. For example,
// IsURL("https://laravel.com") and IsURL("wss://example.com", "wss") return
// true. It gives the same answer as rule.URLSchemes for the same schemes.
func IsURL(s string, schemes ...string) bool {
	if len(schemes) == 0 {
		schemes = textcheck.URLSchemes
	}

	return textcheck.URL(s, schemes)
}

// IsUUID reports whether s is a 36-character hyphenated UUID of any case,
// such as "a0a2a2d2-0b87-4a18-83f2-2529882be2de". Pass a version, such as 4
// or 7, to also require that version and the RFC 9562 variant. Version 0
// accepts only the nil UUID and [UUIDMax] only the max UUID.
func IsUUID(s string, version ...int) bool {
	id, ok := textcheck.ParseUUID(s)
	if !ok || len(version) == 0 {
		return ok
	}
	switch want := version[0]; {
	case want == 0:
		return id == uuid.Nil()
	case want == UUIDMax:
		return id == uuid.Max()
	case id == uuid.Nil() || id == uuid.Max() || id[8]&0xc0 != 0x80:
		return false
	default:
		return int(id[6]>>4) == want
	}
}

// IsULID reports whether s is a 26-character ULID, such as
// "01ARZ3NDEKTSV4RRFFQ69G5FAV". It gives the same answer as the rule.ULID
// validation rule.
func IsULID(s string) bool {
	return textcheck.ULIDPattern.MatchString(s)
}

// IsMatch reports whether s matches any of the regular expression patterns.
// Patterns use Go's RE2 syntax without delimiters, so PHP's '/laravel/i' is
// written "(?i)laravel". IsMatch panics if a pattern is not a valid regular
// expression. With no patterns, IsMatch returns false.
func IsMatch(s string, patterns ...string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool {
		return regexp.MustCompile(pattern).MatchString(s)
	})
}

// Match returns the first capture group of the first match of pattern in s,
// or the whole match when pattern has no group, or "" when nothing matches.
// For example, Match("foo bar", "foo (.*)") returns "bar". Match panics if
// pattern is not a valid regular expression.
func Match(s, pattern string) string {
	compiled := regexp.MustCompile(pattern)
	match := compiled.FindStringSubmatchIndex(s)
	if match == nil {
		return ""
	}
	if len(match) > 2 && match[2] >= 0 {
		return s[match[2]:match[3]]
	}
	// Like PHP, a group 1 that took no part gives "" when a later group did.
	for i := 4; i < len(match); i += 2 {
		if match[i] >= 0 {
			return ""
		}
	}

	return s[match[0]:match[1]]
}

// MatchAll returns the first capture group of every match of pattern in s,
// or each whole match when pattern has no group. For example,
// MatchAll("bar fun bar fly", `f(\w*)`) returns ["un" "ly"]. MatchAll
// returns nil when nothing matches and panics if pattern is not a valid
// regular expression.
func MatchAll(s, pattern string) []string {
	compiled := regexp.MustCompile(pattern)
	matches := compiled.FindAllStringSubmatch(s, -1)
	if len(matches) == 0 {
		return nil
	}
	group := 0
	if compiled.NumSubexp() > 0 {
		group = 1
	}
	all := make([]string, len(matches))
	for i, match := range matches {
		all[i] = match[group]
	}

	return all
}

// ContainsAll reports whether s contains every one of the needles. An empty
// needle is never contained, and with no needles ContainsAll returns false.
// For example, ContainsAll("Taylor Otwell", "Taylor", "Otwell") returns true.
// To check for any one needle, use [strings.Contains] in a loop.
func ContainsAll(s string, needles ...string) bool {
	return len(needles) > 0 && !slices.ContainsFunc(needles, func(needle string) bool {
		return needle == "" || !strings.Contains(s, needle)
	})
}

// ContainsAllFold is like [ContainsAll] but ignores case, so
// ContainsAllFold("Taylor Otwell", "taylor", "otwell") returns true.
func ContainsAllFold(s string, needles ...string) bool {
	lowered := make([]string, len(needles))
	for i, needle := range needles {
		lowered[i] = strings.ToLower(needle)
	}

	return ContainsAll(strings.ToLower(s), lowered...)
}

// Position returns the character position of the first occurrence of needle
// in s, searching from offset, and whether it was found. A negative offset
// counts back from the end of s. For example, Position("Hello, World!", "W")
// returns 7, true. An offset outside s finds nothing.
func Position(s, needle string, offset ...int) (int, bool) {
	runes := []rune(s)
	start := 0
	if len(offset) > 0 {
		start = offset[0]
	}
	if start < 0 {
		start += len(runes)
	}
	if start < 0 || start > len(runes) {
		return -1, false
	}
	rest := string(runes[start:])
	index := strings.Index(rest, needle)
	if index < 0 {
		return -1, false
	}

	return start + utf8.RuneCountInString(rest[:index]), true
}

// Length returns the number of characters in s, not bytes, so
// Length("こんにちは") returns 5.
func Length(s string) int {
	return utf8.RuneCountInString(s)
}

// CharAt returns the character at index in s and whether index is inside s.
// A negative index counts back from the end. For example,
// CharAt("「こんにちは世界」", -2) returns "界", true.
func CharAt(s string, index int) (string, bool) {
	runes := []rune(s)
	if index < 0 {
		index += len(runes)
	}
	if index < 0 || index >= len(runes) {
		return "", false
	}

	return string(runes[index]), true
}
