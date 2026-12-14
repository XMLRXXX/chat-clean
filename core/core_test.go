package core

import (
	"os"
	"testing"
)

func TestDoubao(t *testing.T) {
	raw, err := os.ReadFile("/tmp/sample/sample.json")
	if err != nil {
		t.Skip("no sample")
	}
	res, err := Analyze(string(raw), Opts{Size: 3000, Min: 20, DropThink: true, Dedupe: true, Role: "all"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("adapter=%s rows=%d me=%d ai=%d think=%d dup=%d paras=%d chunks=%d total=%d",
		res.Adapter, res.Rows, res.MeChars, res.AiChars, res.ThinkChars, res.RemovedChars, res.RemovedParas, len(res.Chunks), res.TotalChars)
	if res.Adapter != "豆包" {
		t.Fatalf("adapter %s", res.Adapter)
	}
	if res.Rows != 20 || res.MeChars != 272 || res.AiChars != 3782 || res.ThinkChars != 381 || res.RemovedChars != 201 || res.RemovedParas != 3 {
		t.Fatalf("numbers off: %+v", res)
	}
	if len(res.Chunks) != 2 {
		t.Fatalf("chunks %d", len(res.Chunks))
	}
}
