package pongo2

import (
	"strings"
	"unicode"
)

// stripWhitespace shortens the whitespace of s for Options.TrimWhitespace. A
// template's HTML comes in pieces between its tags: inQuote is the open quote
// and lastChar the last character of the piece before, returned for the next.
func stripWhitespace(s string, inQuote rune, lastChar rune) (string, rune, rune) {
	var buf strings.Builder
	pendingSpace := false

	for _, r := range s {
		if inQuote != 0 {
			buf.WriteRune(r)
			if r == inQuote {
				inQuote = 0
			}
			lastChar = r
			continue
		}

		if r == '"' || r == '\'' {
			if pendingSpace {
				if lastChar != '=' {
					buf.WriteRune(' ')
				}
				pendingSpace = false
			}
			inQuote = r
			buf.WriteRune(r)
			lastChar = r
			continue
		}

		if unicode.IsSpace(r) {
			pendingSpace = true
			continue
		}

		if pendingSpace {
			shouldWrite := true
			if lastChar == '>' && r == '<' {
				shouldWrite = false
			}
			if lastChar == '=' || r == '=' {
				shouldWrite = false
			}
			if (lastChar == '"' || lastChar == '\'') && r == '>' {
				shouldWrite = false
			}
			if lastChar == 0 {
				shouldWrite = false
			}

			if shouldWrite {
				buf.WriteRune(' ')
			}
			pendingSpace = false
		}

		buf.WriteRune(r)
		lastChar = r
	}

	if pendingSpace {
		shouldWrite := true
		if lastChar == '>' || lastChar == '=' || lastChar == 0 {
			shouldWrite = false
		}
		if shouldWrite {
			buf.WriteRune(' ')
		}
	}

	return buf.String(), inQuote, lastChar
}
