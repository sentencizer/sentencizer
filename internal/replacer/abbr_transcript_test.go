package replacer

import (
	"strings"
	"testing"

	"github.com/sentencizer/sentencizer/internal/processor"
)

func TestRepeatedAbbreviationCandidates(t *testing.T) {
	a := NewAbbreviationReplacer(processor.Standard())
	for _, tc := range []struct{ in, want string }{
		{"We plan on improving prices. This is progress.", "We plan on improving prices. This is progress."},
		{"  This is progress.", "This is progress."},
		{"Our Inc Group owns Inc. today.", "Our Inc Group owns Inc∯ today."},
		{"Call Dr. Dr. Jones at ext. 12.", "Call Dr∯ Dr∯ Jones at ext∯ 12."},
		{"Acme Inc. sells for INC. today.", "Acme Inc∯ sells for INC∯ today."},
		{"Café Inc. is in the U.S. today.", "Café Inc∯ is in the U.S∯ today."},
	} {
		if got := a.SearchForAbbreviationsInString(tc.in); got != tc.want {
			t.Errorf("input %q: got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCustomAbbreviationRuleSeesEveryCandidate(t *testing.T) {
	cfg := processor.Standard()
	cfg.Abbreviation.Abbreviations = []string{"inc"}
	calls := 0
	cfg.Abbreviation.ReplacePeriodOfAbbrFn = func(text, match string) string {
		calls++
		return text
	}
	NewAbbreviationReplacer(cfg).SearchForAbbreviationsInString("a inc inc inc")
	if calls != 3 {
		t.Errorf("got %d calls, want 3", calls)
	}
}

func BenchmarkTranscriptAbbreviations(b *testing.B) {
	a := NewAbbreviationReplacer(processor.Standard())
	text := strings.Repeat("Our plan is to improve prices. Acme Inc. is expanding in the U.S. next year. ", 600)
	b.SetBytes(int64(len(text)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.SearchForAbbreviationsInString(text)
	}
}
