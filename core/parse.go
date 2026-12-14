package core

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Row 是一条消息：角色、正文、是否思考、时间、是否会话标题
type Row struct {
	Role  string // "user" / "ai" / ""
	Text  string
	Think bool
	Time  string
	Title bool
}

const (
	RoleUser = "user"
	RoleAI   = "ai"
)

// toText 把任意 JSON 值摊平成文字，绝不出现 [object Object]
func toText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case json.Number:
		return x.String()
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			if s := toText(e); s != "" {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "\n")
	case map[string]any:
		if s, ok := x["text"].(string); ok {
			return s
		}
		if s, ok := x["content"].(string); ok {
			return s
		}
		if c, ok := x["content"]; ok {
			if arr, ok := c.([]any); ok {
				return toText(arr)
			}
		}
		if s, ok := x["value"].(string); ok {
			return s
		}
	}
	return ""
}

func roleOf(r string) string {
	s := strings.ToLower(strings.TrimSpace(r))
	switch s {
	case "user", "human", "me", "customer", "我":
		return RoleUser
	case "assistant", "ai", "bot", "model", "gpt", "claude", "doubao", "ai_assistant":
		return RoleAI
	}
	return ""
}

// ---------- 时间 ----------

var tsLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04",
	"2006-01-02 15:04",
	"2006-01-02",
	"2006/01/02 15:04:05",
	"2006/01/02",
}

func fmtTS(v any) string {
	var t time.Time
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		if x <= 0 {
			return ""
		}
		if x > 1e12 {
			t = time.UnixMilli(int64(x))
		} else {
			t = time.Unix(int64(x), 0)
		}
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return ""
		}
		if isDigits(s) {
			n, _ := strconv.ParseInt(s, 10, 64)
			if n > 1e12 {
				t = time.UnixMilli(n)
			} else {
				t = time.Unix(n, 0)
			}
			break
		}
		ok := false
		for _, l := range tsLayouts {
			if tt, err := time.ParseInLocation(l, s, time.Local); err == nil {
				t, ok = tt, true
				break
			}
		}
		if !ok {
			return ""
		}
	default:
		return ""
	}
	if t.IsZero() || t.Year() < 1971 {
		return ""
	}
	return t.Format("2006-01-02 15:04")
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ---------- 各家适配器 ----------

func parseDoubao(d map[string]any) []Row {
	msgs, _ := d["messages"].([]any)
	out := []Row{}
	for _, m := range msgs {
		mm, _ := m.(map[string]any)
		if mm == nil {
			continue
		}
		frags, _ := mm["fragments"].([]any)
		for _, f := range frags {
			fm, _ := f.(map[string]any)
			if fm == nil {
				continue
			}
			typ, _ := fm["type"].(string)
			body := strings.TrimSpace(toText(fm["content"]))
			if body == "" {
				continue
			}
			switch typ {
			case "THINK", "TIP", "CONTENT_RISK":
				out = append(out, Row{Think: true, Text: body})
			case "REQUEST":
				out = append(out, Row{Role: RoleUser, Text: body})
			case "RESPONSE":
				out = append(out, Row{Role: RoleAI, Text: body})
			case "SEARCH", "TOOL", "CITATION":
				out = append(out, Row{Think: true, Text: body})
			default:
				out = append(out, Row{Text: body})
			}
		}
	}
	return out
}

func detectDoubao(d any) bool {
	m, _ := d.(map[string]any)
	if m == nil {
		return false
	}
	msgs, _ := m["messages"].([]any)
	for _, x := range msgs {
		mm, _ := x.(map[string]any)
		if mm == nil {
			continue
		}
		if _, ok := mm["fragments"].([]any); ok {
			return true
		}
	}
	return false
}

func parseChatGPT(d []any) []Row {
	out := []Row{}
	for _, c := range d {
		conv, _ := c.(map[string]any)
		if conv == nil {
			continue
		}
		mapping, _ := conv["mapping"].(map[string]any)
		nodeID, _ := conv["current_node"].(string)
		chain := []map[string]any{}
		guard := map[string]bool{}
		for nodeID != "" && !guard[nodeID] {
			guard[nodeID] = true
			n, ok := mapping[nodeID].(map[string]any)
			if !ok {
				break
			}
			chain = append(chain, n)
			nodeID, _ = n["parent"].(string)
		}
		// 反转
		for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
			chain[i], chain[j] = chain[j], chain[i]
		}
		if len(chain) == 0 {
			keys := make([]string, 0, len(mapping))
			for k := range mapping {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				n, _ := mapping[k].(map[string]any)
				if n == nil {
					continue
				}
				if msg, ok := n["message"].(map[string]any); ok && msg != nil {
					if _, has := n["children"]; !has {
						chain = append(chain, n)
					}
				}
			}
		}
		rows := []Row{}
		for _, n := range chain {
			msg, _ := n["message"].(map[string]any)
			if msg == nil {
				continue
			}
			author, _ := msg["author"].(map[string]any)
			if author == nil {
				continue
			}
			ar, _ := author["role"].(string)
			if ar != "user" && ar != "assistant" {
				continue
			}
			var text string
			if content, ok := msg["content"].(map[string]any); ok {
				text = strings.TrimSpace(toText(content["parts"]))
			}
			if text == "" {
				continue
			}
			r := Row{Role: RoleAI, Text: text}
			if ar == "user" {
				r.Role = RoleUser
			}
			if ct, ok := msg["create_time"]; ok {
				r.Time = fmtTS(ct)
			}
			rows = append(rows, r)
		}
		if title, ok := conv["title"].(string); ok && title != "" && len(rows) > 0 {
			out = append(out, Row{Title: true, Text: title})
		}
		out = append(out, rows...)
	}
	return out
}

func detectChatGPT(d any) bool {
	arr, ok := d.([]any)
	if !ok || len(arr) == 0 {
		return false
	}
	first, _ := arr[0].(map[string]any)
	if first == nil {
		return false
	}
	_, ok = first["mapping"]
	return ok
}

func parseClaude(d []any) []Row {
	out := []Row{}
	for _, c := range d {
		conv, _ := c.(map[string]any)
		if conv == nil {
			continue
		}
		rows := []Row{}
		msgs, _ := conv["chat_messages"].([]any)
		for _, m := range msgs {
			mm, _ := m.(map[string]any)
			if mm == nil {
				continue
			}
			sender, _ := mm["sender"].(string)
			r := roleOf(sender)
			var text, think strings.Builder
			if blocks, ok := mm["content"].([]any); ok {
				for _, b := range blocks {
					bm, _ := b.(map[string]any)
					if bm == nil {
						continue
					}
					typ, _ := bm["type"].(string)
					switch typ {
					case "thinking", "reasoning":
						s := toText(bm["thinking"])
						if s == "" {
							s = toText(bm["text"])
						}
						think.WriteString(s + "\n")
					case "text", "":
						text.WriteString(toText(bm) + "\n")
					}
				}
			}
			if strings.TrimSpace(text.String()) == "" {
				if s, ok := mm["text"].(string); ok {
					text.WriteString(s)
				}
			}
			created, _ := mm["created_at"].(string)
			if strings.TrimSpace(think.String()) != "" {
				rows = append(rows, Row{Think: true, Text: strings.TrimSpace(think.String())})
			}
			if strings.TrimSpace(text.String()) != "" && r != "" {
				rows = append(rows, Row{Role: r, Text: strings.TrimSpace(text.String()), Time: created})
			}
		}
		if name, ok := conv["name"].(string); ok && name != "" && len(rows) > 0 {
			out = append(out, Row{Title: true, Text: name})
		}
		out = append(out, rows...)
	}
	return out
}

func detectClaude(d any) bool {
	arr, ok := d.([]any)
	if !ok || len(arr) == 0 {
		return false
	}
	first, _ := arr[0].(map[string]any)
	if first == nil {
		return false
	}
	_, ok = first["chat_messages"].([]any)
	return ok
}

func parseGenericArr(arr []any) []Row {
	out := []Row{}
	for _, x := range arr {
		m, _ := x.(map[string]any)
		if m == nil {
			continue
		}
		r := roleOf(toText(m["role"]))
		if r == "" {
			r = roleOf(toText(m["sender"]))
		}
		if r == "" {
			if iu, ok := m["is_user"].(bool); ok {
				if iu {
					r = RoleUser
				} else {
					r = RoleAI
				}
			}
		}
		if r == "" {
			continue
		}
		text := strings.TrimSpace(toText(m["content"]))
		if text == "" {
			text = strings.TrimSpace(toText(m["text"]))
		}
		if text == "" {
			text = strings.TrimSpace(toText(m["message"]))
		}
		if text == "" {
			text = strings.TrimSpace(toText(m["parts"]))
		}
		if text == "" {
			continue
		}
		rw := Row{Role: r, Text: text}
		for _, k := range []string{"create_time", "created_at", "time"} {
			if v, ok := m[k]; ok {
				if s := fmtTS(v); s != "" {
					rw.Time = s
					break
				}
			}
		}
		out = append(out, rw)
	}
	return out
}

func detectGeneric(d any) bool {
	arr, ok := d.([]any)
	if !ok || len(arr) == 0 {
		return false
	}
	first, _ := arr[0].(map[string]any)
	if first == nil {
		return false
	}
	_, a := first["role"]
	_, b := first["sender"]
	_, c := first["is_user"]
	return a || b || c
}

// BuildRows 识别格式并解析。纯文本返回 adapter="纯文本"。
func BuildRows(raw string) (adapter string, rows []Row, err error) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
		return "纯文本", []Row{{Text: raw}}, nil
	}
	var data any
	if e := json.Unmarshal([]byte(raw), &data); e != nil {
		return "", nil, fmt.Errorf("JSON 解析失败：%v", e)
	}
	if s, ok := data.(string); ok {
		return "纯文本", []Row{{Text: s}}, nil
	}

	switch {
	case detectDoubao(data):
		return "豆包", parseDoubao(data.(map[string]any)), nil
	case detectChatGPT(data):
		return "ChatGPT", parseChatGPT(data.([]any)), nil
	case detectClaude(data):
		return "Claude", parseClaude(data.([]any)), nil
	case detectGeneric(data):
		return "通用", parseGenericArr(data.([]any)), nil
	}
	if m, ok := data.(map[string]any); ok {
		if msgs, ok := m["messages"].([]any); ok {
			return "通用会话", parseGenericArr(msgs), nil
		}
	}

	keys := ""
	if arr, ok := data.([]any); ok {
		keys = fmt.Sprintf("数组，长度 %d", len(arr))
	} else if m, ok := data.(map[string]any); ok {
		ks := make([]string, 0, len(m))
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		if len(ks) > 8 {
			ks = ks[:8]
		}
		keys = strings.Join(ks, ", ")
	}
	return "", nil, fmt.Errorf("认不出这个格式。顶层是：%s", keys)
}