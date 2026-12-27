package template

import "strings"

// joinBlockNewlines turns newlines inside Jinja block/variable tags
// into spaces outside string literals, before gonja's parser sees
// them. gonja v2.9.1's parser rejects a parenthesised condition that
// spans lines ("Unbalanced parenthesis" on the `(`), while Jinja2
// treats a newline in an expression as ordinary whitespace. Replacing
// it with a space is the same expression with the same meaning.
//
// Text outside tags, string literals inside tags, and raw blocks are
// left byte-for-byte unchanged.
func joinBlockNewlines(src string) string {
	if !strings.ContainsAny(src, "\n\r") {
		return src
	}
	var out strings.Builder
	out.Grow(len(src))
	raw := false
	for i := 0; i < len(src); {
		start, end, ok := nextJinjaBlock(src, i)
		if !ok {
			out.WriteString(src[i:])
			break
		}
		if src[start+1] == '#' { // comment: newlines are not syntax
			out.WriteString(src[i:end])
			i = end
			continue
		}
		body := src[start:end]
		tag := strings.TrimSpace(body[2 : len(body)-2])
		tag = strings.TrimSpace(strings.Trim(tag, "-+"))
		if src[start+1] == '%' {
			if raw {
				out.WriteString(src[i:end])
				if tag == "endraw" {
					raw = false
				}
				i = end
				continue
			}
			if tag == "raw" {
				raw = true
			}
		} else if raw {
			out.WriteString(src[i:end])
			i = end
			continue
		}
		out.WriteString(src[i:start])
		out.WriteString(spaceNewlinesOutsideLiterals(body))
		i = end
	}
	return out.String()
}

func spaceNewlinesOutsideLiterals(block string) string {
	var out strings.Builder
	out.Grow(len(block))
	for i := 0; i < len(block); {
		c := block[i]
		if c == '\'' || c == '"' {
			end := skipLiteral(block, i)
			out.WriteString(block[i:end])
			i = end
			continue
		}
		if c == '\n' || c == '\r' {
			out.WriteByte(' ')
		} else {
			out.WriteByte(c)
		}
		i++
	}
	return out.String()
}
