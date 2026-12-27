package process

import (
	"regexp"
	"strings"
)

// ExclusionPatterns matches lines that should NOT be flagged as errors
// even if they match an error trigger pattern (false positive suppression).
var ExclusionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b0\s+errors?\b`),
	regexp.MustCompile(`(?i)error\s*handl`),
	regexp.MustCompile(`(?i)Failed to find cached`),
	regexp.MustCompile(`(?i)error.?free`),
	regexp.MustCompile(`(?i)\bno\s+errors?\b`),
	// Code that mentions errors: "if err.error", "onError", "handleError"
	regexp.MustCompile(`(?i)\bif\b[\s(!]*(?:\w+\.)*error\b`),
	regexp.MustCompile(`(?i)\b(?:on|handle)[ _-]?errors?\b`),
	regexp.MustCompile(`(?i)warning:\s*.*deprecated`),
}

// namedErrorRe matches a line that starts with an error's type, such as
// "TypeError: ..." or "Uncaught RangeError: ...". It is always an error, even
// when its message contains an excluded phrase.
var namedErrorRe = regexp.MustCompile(`^\s*(?:Uncaught\s+(?:\(in promise\)\s+)?)?(?:[A-Z]\w*)?(?:Error|Exception):\s*\S`)

// ErrorDetector combines trigger patterns with exclusion patterns
// to reduce false positives in error detection.
type ErrorDetector struct {
	triggers   []*regexp.Regexp
	exclusions []*regexp.Regexp
	redAnsi    *regexp.Regexp
}

// NewErrorDetector creates an ErrorDetector with the default trigger
// and exclusion pattern sets.
func NewErrorDetector() *ErrorDetector {
	return &ErrorDetector{
		triggers:   ErrorPatterns,
		exclusions: ExclusionPatterns,
		redAnsi:    redAnsiRe,
	}
}

// IsError returns true if the line matches a trigger pattern or contains
// red ANSI coloring, AND does not match any exclusion pattern.
func (d *ErrorDetector) IsError(line string) bool {
	stripped := StripAnsi(line)

	// Most lines contain none of the words the triggers need, so skip the
	// regexes unless the line is red.
	if !mayMatchTrigger(stripped) &&
		(strings.IndexByte(line, '\x1b') < 0 || !d.redAnsi.MatchString(line)) {
		return false
	}

	// Check exclusions first — if any match, suppress
	for _, ex := range d.exclusions {
		if ex.MatchString(stripped) {
			return namedErrorRe.MatchString(stripped)
		}
	}

	// Check triggers
	for _, re := range d.triggers {
		if re.MatchString(stripped) {
			return true
		}
	}

	// Check red ANSI coloring on original line
	return d.redAnsi.MatchString(line)
}

// triggerWords holds, in lower case, a word every keyword trigger in
// ErrorPatterns contains. Keep it in step with ErrorPatterns.
var triggerWords = [...]string{"error", "exception", "failed", "fatal"}

// mayMatchTrigger reports whether a line could match ErrorPatterns.
// It can say yes to a line that does not match, but never no to one that does.
func mayMatchTrigger(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] | 0x20 {
		case 'a': // stack frames: "at" and then white space
			if i+2 < len(s) && s[i] == 'a' && s[i+1] == 't' &&
				(s[i+2] == ' ' || (s[i+2] >= '\t' && s[i+2] <= '\r')) {
				return true
			}
		case 'e', 'f':
			for _, w := range triggerWords {
				if len(s)-i >= len(w) && strings.EqualFold(s[i:i+len(w)], w) {
					return true
				}
			}
		}
	}
	return false
}
