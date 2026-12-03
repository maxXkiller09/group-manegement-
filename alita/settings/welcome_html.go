package settings

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	welcomeTagPattern    = regexp.MustCompile(`^</?([a-zA-Z][a-zA-Z0-9]*)(?:\s+([^<>]*))?\s*/?>$`)
	welcomeAttrPattern   = regexp.MustCompile(`^([a-zA-Z-]+)="([^"]*)"$`)
	welcomeEntityPattern = regexp.MustCompile(`&(amp|lt|gt|quot|#39|#[0-9]+|#x[0-9a-fA-F]+);`)
	welcomeURLPattern    = regexp.MustCompile(`^(https?://[^\s<>]+|tg://user\?id=[0-9]+)$`)
)

func validateWelcomeTag(raw string) (string, bool, error) {
	match := welcomeTagPattern.FindStringSubmatch(raw)
	if match == nil {
		return "", false, fmt.Errorf("welcome text contains an invalid HTML tag")
	}
	name := strings.ToLower(match[1])
	closing := strings.HasPrefix(raw, "</")
	selfClosing := strings.HasSuffix(raw, "/>")
	attrs := strings.TrimSpace(match[2])
	switch name {
	case "b", "strong", "i", "em", "u", "ins", "s", "strike", "del", "code", "pre", "blockquote":
		if attrs != "" || selfClosing {
			return "", false, fmt.Errorf("HTML tag %q does not accept attributes", name)
		}
	case "br":
		if attrs != "" || closing {
			return "", false, fmt.Errorf("HTML tag br must be a simple opening tag")
		}
	case "a":
		if err := validateWelcomeLink(attrs, closing, selfClosing); err != nil {
			return "", false, err
		}
	case "span":
		if err := validateWelcomeSpoiler(attrs, closing, selfClosing); err != nil {
			return "", false, err
		}
	default:
		return "", false, fmt.Errorf("HTML tag %q is not allowed", name)
	}
	return name, closing, nil
}

func validateWelcomeLink(attrs string, closing, selfClosing bool) error {
	if closing {
		if attrs != "" || selfClosing {
			return fmt.Errorf("invalid closing a tag")
		}
		return nil
	}
	attr := welcomeAttrPattern.FindStringSubmatch(attrs)
	if attr == nil || attr[1] != "href" || !welcomeURLPattern.MatchString(attr[2]) || selfClosing {
		return fmt.Errorf("links must use one safe href attribute")
	}
	return nil
}

func validateWelcomeSpoiler(attrs string, closing, selfClosing bool) error {
	if closing {
		if attrs != "" || selfClosing {
			return fmt.Errorf("invalid closing span tag")
		}
		return nil
	}
	attr := welcomeAttrPattern.FindStringSubmatch(attrs)
	if attr == nil || attr[1] != "class" || attr[2] != "tg-spoiler" || selfClosing {
		return fmt.Errorf("span only supports class=tg-spoiler")
	}
	return nil
}

// validateWelcomeHTML accepts only Telegram's basic formatting tags and a
// narrow set of safe attributes. It rejects malformed nesting, arbitrary
// attributes, event handlers, and non-HTTP links.
func validateWelcomeHTML(input string) error {
	stack := make([]string, 0, 8)
	for i := 0; i < len(input); {
		if input[i] == '&' {
			loc := welcomeEntityPattern.FindStringIndex(input[i:])
			if loc == nil || loc[0] != 0 {
				return fmt.Errorf("welcome text contains an unsupported HTML entity")
			}
			i += loc[1]
			continue
		}
		if input[i] != '<' {
			if input[i] == '>' {
				return fmt.Errorf("welcome text contains an unescaped HTML delimiter")
			}
			i++
			continue
		}
		end := strings.IndexByte(input[i:], '>')
		if end < 0 {
			return fmt.Errorf("welcome text contains an incomplete HTML tag")
		}
		name, closing, err := validateWelcomeTag(input[i : i+end+1])
		if err != nil {
			return err
		}
		if closing {
			if len(stack) == 0 || stack[len(stack)-1] != name {
				return fmt.Errorf("HTML tag %q is not properly nested", name)
			}
			stack = stack[:len(stack)-1]
		} else if name != "br" {
			stack = append(stack, name)
		}
		i += end + 1
	}
	if len(stack) != 0 {
		return fmt.Errorf("HTML tag %q is not closed", stack[len(stack)-1])
	}
	return nil
}
