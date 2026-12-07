package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type argRef struct {
	Name string
}

type messageEntry struct {
	raw  string
	args []argRef
}

func (m messageEntry) Args() []argRef { return m.args }
func (m messageEntry) String() string { return m.raw }

// englishCatalog provides zero-dependency formatting of locales/en.json messages,
// including placeholders ({name}) and ICU plural / select forms.
type englishCatalog struct {
	msgs map[string]messageEntry
}

func newEnglishCatalog(fs embed.FS) (*englishCatalog, error) {
	raw, err := fs.ReadFile("en.json")
	if err != nil {
		return nil, err
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	msgs := make(map[string]messageEntry, len(obj))
	for k, v := range obj {
		if strings.HasPrefix(k, "@") {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		msgs[k] = messageEntry{
			raw:  s,
			args: extractArgRefs(s),
		}
	}
	return &englishCatalog{msgs: msgs}, nil
}

func (c *englishCatalog) Languages() []string {
	return []string{"en"}
}

func (c *englishCatalog) Message(_ string, key string) (messageEntry, string, bool) {
	if c == nil {
		return messageEntry{}, "", false
	}
	m, ok := c.msgs[key]
	if !ok {
		return messageEntry{}, "", false
	}
	return m, "en", true
}

func (c *englishCatalog) Format(_ string, key string, args map[string]any) string {
	m, _, ok := c.Message("en", key)
	if !ok {
		return key
	}
	return formatICU(m.raw, args, "")
}

func currentLocale() string { return "en" }

func formatICU(tmpl string, args map[string]any, pound string) string {
	if strings.IndexByte(tmpl, '{') < 0 && (pound == "" || strings.IndexByte(tmpl, '#') < 0) {
		return tmpl
	}
	var sb strings.Builder
	sb.Grow(len(tmpl))
	for i := 0; i < len(tmpl); {
		ch := tmpl[i]
		if ch == '#' && pound != "" {
			sb.WriteString(pound)
			i++
			continue
		}
		if ch != '{' {
			sb.WriteByte(ch)
			i++
			continue
		}
		end := findMatchingBrace(tmpl, i)
		if end < 0 {
			sb.WriteString(tmpl[i:])
			break
		}
		expr := strings.TrimSpace(tmpl[i+1 : end])
		i = end + 1
		sb.WriteString(evalICUExpr(expr, args))
	}
	return sb.String()
}

func findMatchingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func evalICUExpr(expr string, args map[string]any) string {
	comma := strings.IndexByte(expr, ',')
	if comma < 0 {
		if args != nil {
			if v, ok := args[expr]; ok {
				return fmt.Sprint(v)
			}
		}
		return "{" + expr + "}"
	}
	argName := strings.TrimSpace(expr[:comma])
	rest := strings.TrimSpace(expr[comma+1:])
	comma2 := strings.IndexByte(rest, ',')
	if comma2 < 0 {
		return "{" + argName + "}"
	}
	kind := strings.ToLower(strings.TrimSpace(rest[:comma2]))
	branchesStr := strings.TrimSpace(rest[comma2+1:])
	branches := parseICUBranches(branchesStr)

	var rawVal any
	if args != nil {
		rawVal = args[argName]
	}

	switch kind {
	case "plural":
		n := toInt64(rawVal)
		rawStr := strconv.FormatInt(n, 10)
		poundStr := formatThousands(n)
		exactKey := "=" + rawStr
		if body, ok := branches[exactKey]; ok {
			return formatICU(body, args, poundStr)
		}
		if n == 1 {
			if body, ok := branches["one"]; ok {
				return formatICU(body, args, poundStr)
			}
		}
		if body, ok := branches["other"]; ok {
			return formatICU(body, args, poundStr)
		}
	case "select":
		valStr := fmt.Sprint(rawVal)
		if rawVal == nil {
			valStr = ""
		}
		if body, ok := branches[valStr]; ok {
			return formatICU(body, args, "")
		}
		if body, ok := branches["other"]; ok {
			return formatICU(body, args, "")
		}
	}
	return ""
}

func parseICUBranches(s string) map[string]string {
	out := make(map[string]string, 4)
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		if i >= len(s) {
			break
		}
		keyStart := i
		for i < len(s) && s[i] != '{' && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		key := s[keyStart:i]
		for i < len(s) && s[i] != '{' {
			i++
		}
		if i >= len(s) {
			break
		}
		end := findMatchingBrace(s, i)
		if end < 0 {
			break
		}
		out[key] = s[i+1 : end]
		i = end + 1
	}
	return out
}

func formatThousands(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	lead := len(s) % 3
	if lead == 0 {
		lead = 3
	}
	b.WriteString(s[:lead])
	for i := lead; i < len(s); i += 3 {
		b.WriteByte(',')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func toInt64(v any) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case uint64:
		return int64(x)
	case float64:
		return int64(x)
	case float32:
		return int64(x)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		return n
	default:
		return 0
	}
}

func extractArgRefs(s string) []argRef {
	var seen map[string]bool
	var out []argRef
	for i := 0; i < len(s); {
		if s[i] != '{' {
			i++
			continue
		}
		end := findMatchingBrace(s, i)
		if end < 0 {
			break
		}
		inner := strings.TrimSpace(s[i+1 : end])
		name := inner
		if c := strings.IndexByte(inner, ','); c >= 0 {
			name = strings.TrimSpace(inner[:c])
		}
		if name != "" {
			if seen == nil {
				seen = make(map[string]bool, 4)
			}
			if !seen[name] {
				seen[name] = true
				out = append(out, argRef{Name: name})
			}
		}
		i = end + 1
	}
	return out
}

var datePresetWordsMap = map[string]string{
	"today":      "today",
	"yesterday":  "yesterday",
	"this-week":  "this week",
	"last-week":  "last week",
	"this-month": "this month",
	"last-month": "last month",
	"this-year":  "this year",
	"last-year":  "last year",
}

// DatePresetWords returns the localized English phrase for a named date query preset.
func DatePresetWords(preset string) (string, bool) {
	w, ok := datePresetWordsMap[preset]
	return w, ok
}
