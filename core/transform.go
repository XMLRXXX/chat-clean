package core

import (
	"fmt"
	"regexp"
	"strings"
)

// Opts 是界面上那几个选项
type Opts struct {
	Size      int    // 每块字数上限
	Min       int    // 去重门槛（段落长度）
	DropThink bool   // 丢掉思考块
	Dedupe    bool   // 删除重复段
	KeepTime  bool   // 保留时间戳
	Role      string // all / me / ai
}

// Normalize 把界面输入夹到合法区间，跟网页版口径一致
func (o *Opts) Normalize() {
	if o.Size < 200 || o.Size > 20000 {
		o.Size = 3000
	}
	if o.Min < 10 || o.Min > 500 {
		o.Min = 20
	}
	switch o.Role {
	case "me", "ai", "all":
	default:
		o.Role = "all"
	}
}

var paraSplit = regexp.MustCompile(`\n{2,}`)
var spaceRun = regexp.MustCompile("[ \t\u3000]+")
var nlSpace = regexp.MustCompile(`\s*\n\s*`)

func normKey(s string) string {
	s = spaceRun.ReplaceAllString(s, " ")
	s = nlSpace.ReplaceAllString(s, "\n")
	return strings.TrimSpace(s)
}

// dedupe 按「角色 + 段落」判重，返回删掉的字数与段数
func dedupe(rows []Row, minLen int) (out []Row, removedChars, removedParas int) {
	seen := map[string]bool{}
	out = make([]Row, 0, len(rows))
	for _, r := range rows {
		if r.Title || r.Think || r.Text == "" {
			out = append(out, r)
			continue
		}
		kept := []string{}
		for _, p := range paraSplit.Split(r.Text, -1) {
			t := strings.TrimSpace(p)
			if t == "" {
				continue
			}
			if len([]rune(t)) >= minLen {
				key := r.Role + "|" + normKey(t)
				if seen[key] {
					removedChars += len([]rune(t))
					removedParas++
					continue
				}
				seen[key] = true
			}
			kept = append(kept, t)
		}
		if len(kept) > 0 {
			nr := r
			nr.Text = strings.Join(kept, "\n\n")
			out = append(out, nr)
		}
	}
	return out, removedChars, removedParas
}

type unit struct {
	code bool
	text string
}

// splitLong 先按 ``` 围栏分段，代码块整块不拆；普通段落按句号优先切断
func splitLong(text string, size int) []string {
	lines := strings.Split(text, "\n")
	segs := []unit{}
	buf := []string{}
	var code []string
	inCode := false

	for _, ln := range lines {
		if strings.HasPrefix(strings.TrimSpace(ln), "```") {
			if !inCode {
				if len(buf) > 0 {
					segs = append(segs, unit{false, strings.Join(buf, "\n")})
					buf = nil
				}
				inCode = true
				code = []string{ln}
			} else {
				code = append(code, ln)
				segs = append(segs, unit{true, strings.Join(code, "\n")})
				code = nil
				inCode = false
			}
			continue
		}
		if inCode {
			code = append(code, ln)
		} else {
			buf = append(buf, ln)
		}
	}
	if inCode {
		segs = append(segs, unit{true, strings.Join(code, "\n")}) // 没闭合也整段留下
	}
	if len(buf) > 0 {
		segs = append(segs, unit{false, strings.Join(buf, "\n")})
	}

	units := []unit{}
	for _, s := range segs {
		if s.code {
			units = append(units, unit{true, s.text})
			continue
		}
		for _, p := range paraSplit.Split(s.text, -1) {
			rest := []rune(strings.TrimSpace(p))
			if len(rest) == 0 {
				continue
			}
			for len(rest) > size {
				cut := lastIndexRune(rest, '。', size)
				if cut < size/2 {
					cut = lastIndexRune(rest, '\n', size)
				}
				if cut < size/2 {
					cut = lastIndexRune(rest, '，', size)
				}
				if cut < size/2 {
					cut = size
				}
				units = append(units, unit{false, string(rest[:cut])})
				rest = rest[cut:]
			}
			if len(strings.TrimSpace(string(rest))) > 0 {
				units = append(units, unit{false, string(rest)})
			}
		}
	}

	out := []string{}
	cur := []string{}
	curLen := 0
	flush := func() {
		if len(cur) > 0 {
			out = append(out, strings.Join(cur, "\n\n"))
			cur = nil
			curLen = 0
		}
	}
	for _, u := range units {
		n := len([]rune(u.text))
		if curLen > 0 && curLen+n+2 > size {
			flush()
		}
		if u.code && n > size {
			flush()
			out = append(out, u.text)
			continue
		}
		cur = append(cur, u.text)
		curLen += n + 2
	}
	flush()
	return out
}

// lastIndexRune 在 runes[:limit] 里找最后一个 c，返回它的下标；找不到返回 -1
func lastIndexRune(rs []rune, c rune, limit int) int {
	if limit > len(rs) {
		limit = len(rs)
	}
	for i := limit - 1; i >= 0; i-- {
		if rs[i] == c {
			return i
		}
	}
	return -1
}

func buildBlocks(rows []Row, o Opts) []string {
	blocks := []string{}
	for _, r := range rows {
		if r.Title {
			blocks = append(blocks, "〇 "+r.Text)
			continue
		}
		if r.Think {
			if !o.DropThink {
				blocks = append(blocks, "〔思考过程〕\n"+r.Text)
			}
			continue
		}
		if r.Text == "" {
			continue
		}
		if r.Role != "" && o.Role == "me" && r.Role != RoleUser {
			continue
		}
		if r.Role != "" && o.Role == "ai" && r.Role != RoleAI {
			continue
		}
		head := "【AI】:"
		if r.Role == RoleUser {
			head = "【我】:"
		}
		timePrefix := ""
		if o.KeepTime && r.Time != "" {
			timePrefix = fmt.Sprintf("〔%s〕\n", r.Time)
		}
		blocks = append(blocks, timePrefix+head+"\n"+r.Text)
	}
	return blocks
}

func chunkBlocks(blocks []string, size int) []string {
	chunks := []string{}
	cur := []string{}
	curLen := 0
	flush := func() {
		if len(cur) > 0 {
			chunks = append(chunks, strings.Join(cur, "\n\n"))
			cur = nil
			curLen = 0
		}
	}
	for _, b := range blocks {
		n := len([]rune(b))
		if n <= size {
			if curLen > 0 && curLen+n+2 > size {
				flush()
			}
			cur = append(cur, b)
			curLen += n + 2
			continue
		}
		flush()
		pieces := splitLong(b, size)
		for i, p := range pieces {
			if i < len(pieces)-1 {
				chunks = append(chunks, p)
			} else {
				cur = append(cur, p)
				curLen = len([]rune(p))
			}
		}
	}
	flush()
	out := chunks[:0]
	for _, c := range chunks {
		if strings.TrimSpace(c) != "" {
			out = append(out, c)
		}
	}
	return out
}

// Result 是一次试算的全部结果
type Result struct {
	Adapter      string
	Rows         int
	SrcBytes     int
	MeChars      int
	AiChars      int
	ThinkChars   int
	RemovedChars int
	RemovedParas int
	Chunks       []string
	TotalChars   int
	Snippet      string
	Foot         string
}

// Analyze 试算：过滤 → 去重 → 统计 → 组装 → 切块
func Analyze(raw string, o Opts) (*Result, error) {
	o.Normalize()
	adapter, rows, err := BuildRows(raw)
	if err != nil {
		return nil, err
	}

	filtered := make([]Row, 0, len(rows))
	for _, r := range rows {
		if r.Title || r.Think || r.Role == "" {
			filtered = append(filtered, r)
			continue
		}
		if o.Role == "all" {
			filtered = append(filtered, r)
		} else if o.Role == "me" && r.Role == RoleUser {
			filtered = append(filtered, r)
		} else if o.Role == "ai" && r.Role == RoleAI {
			filtered = append(filtered, r)
		}
	}

	kept := filtered
	removedChars, removedParas := 0, 0
	if o.Dedupe {
		kept, removedChars, removedParas = dedupe(filtered, o.Min)
	}

	me, ai, think := 0, 0, 0
	for _, r := range kept {
		if r.Text == "" {
			continue
		}
		if r.Think {
			if o.DropThink {
				think += len([]rune(r.Text))
			}
			continue
		}
		switch r.Role {
		case RoleUser:
			me += len([]rune(r.Text))
		case RoleAI:
			ai += len([]rune(r.Text))
		default:
			me += len([]rune(r.Text)) // 纯文本没有角色，算进「我」这一栏
		}
	}

	blocks := buildBlocks(kept, o)
	chunks := chunkBlocks(blocks, o.Size)
	if chunks == nil {
		chunks = []string{}
	}
	total := 0
	for _, c := range chunks {
		total += len([]rune(c))
	}

	res := &Result{
		Adapter:      adapter,
		Rows:         len(kept),
		SrcBytes:     len([]byte(raw)),
		MeChars:      me,
		AiChars:      ai,
		ThinkChars:   think,
		RemovedChars: removedChars,
		RemovedParas: removedParas,
		Chunks:       chunks,
		TotalChars:   total,
	}
	if len(chunks) > 0 {
		rs := []rune(chunks[0])
		s := string(rs)
		if len(rs) > 300 {
			s = string(rs[:300]) + "\n…"
		}
		res.Snippet = s
	} else {
		res.Snippet = "（没有正文）"
	}

	foot := fmt.Sprintf("将切 %d 块 · 正文 %d 字 · 每块上限 %d", len(chunks), total, o.Size)
	if o.Dedupe && removedParas > 0 {
		foot += fmt.Sprintf(" · 去重删掉 %d 段", removedParas)
	}
	if o.Role == "me" {
		foot += " · 只留我说的"
	} else if o.Role == "ai" {
		foot += " · 只留 AI 说的"
	}
	if adapter == "纯文本" && o.Role != "all" {
		foot += " · 纯文本没有角色，筛选没生效"
	}
	res.Foot = foot
	return res, nil
}