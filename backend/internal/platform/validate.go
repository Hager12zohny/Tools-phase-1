package platform

import (
	"math"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	emailPattern = regexp.MustCompile(
		`^[a-z0-9](?:[a-z0-9._%+-]{0,62}[a-z0-9])?@(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,24}$`)

	egyptMobilePattern = regexp.MustCompile(`^01[0125][0-9]{8}$`)
	phoneSeparators    = regexp.MustCompile(`[\s\-().]`)
	nameChars          = regexp.MustCompile(`^[\p{L}\p{M}' .-]+$`)
	spaces             = regexp.MustCompile(`\s+`)
)

func CollapseSpaces(s string) string {
	return spaces.ReplaceAllString(strings.TrimSpace(s), " ")
}

func NormalizeEmail(e string) string {
	return strings.ToLower(strings.TrimSpace(e))
}

func EmailError(e string) string {
	switch {
	case e == "":
		return "Email is required"
	case len(e) > 254:
		return "Email must be at most 254 characters"
	case !emailPattern.MatchString(e) || strings.Contains(e, ".."):
		return "Enter a valid email address, e.g. name@example.com"
	}
	return ""
}

func NormalizeEgyptPhone(p string) string {
	p = phoneSeparators.ReplaceAllString(strings.TrimSpace(p), "")
	switch {
	case strings.HasPrefix(p, "+20"):
		p = "0" + p[3:]
	case strings.HasPrefix(p, "0020"):
		p = "0" + p[4:]
	case strings.HasPrefix(p, "20") && len(p) == 12:
		p = "0" + p[2:]
	}
	return p
}

func EgyptPhoneError(label, p string) string {
	if p == "" {
		return label + " is required"
	}
	if !egyptMobilePattern.MatchString(p) {
		return "Enter a valid Egyptian mobile number (11 digits starting with 010, 011, 012 or 015)"
	}
	return ""
}

func PersonNameError(label, n string) string {
	length := utf8.RuneCountInString(n)
	first, _ := utf8.DecodeRuneInString(n)
	switch {
	case n == "":
		return label + " is required"
	case length < 3:
		return label + " must be at least 3 characters"
	case length > 60:
		return label + " must be at most 60 characters"
	case !nameChars.MatchString(n) || !unicode.IsLetter(first):
		return label + " can only contain letters, spaces, apostrophes, dots and hyphens"
	}
	return ""
}

func TextError(label, s string, min, max int) string {
	length := utf8.RuneCountInString(s)
	switch {
	case s == "":
		return label + " is required"
	case length < min:
		return label + " is too short"
	case length > max:
		return label + " is too long"
	}
	return ""
}

func HasMaxDecimals(v float64, n int) bool {
	scaled := v * math.Pow10(n)
	return math.Abs(scaled-math.Round(scaled)) < 1e-6
}
