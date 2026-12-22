package sentencizer_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sentencizer/sentencizer"
)

func TestSplitLongQuotes(t *testing.T) {
	for _, tt := range []struct {
		name, quote, tail string
		want              []string
	}{
		{"straight", `"One sentence. Second sentence."`, " Next.", []string{`"One sentence.`, `Second sentence."`, "Next."}},
		{"curly", "“Café opens. We meet. They go.”", " Next.", []string{"“Café opens.", "We meet.", "They go.”", "Next."}},
		{"attribution", `"The dog ran. The cat slept!"`, " she said.", []string{`"The dog ran.`, `The cat slept!" she said.`}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text := tt.quote + tt.tail
			plain := sentencizer.NewSegmenter("en").Segment(text)
			for _, limit := range []int{-1, 0, len(tt.quote)} {
				if got := sentencizer.NewSegmenter("en", sentencizer.SplitLongQuotes(limit)).Segment(text); !reflect.DeepEqual(got, plain) {
					t.Fatalf("limit %d changed default segmentation: %q", limit, got)
				}
			}
			seg := sentencizer.NewSegmenter("en", sentencizer.SplitLongQuotes(len(tt.quote)-1))
			if got := seg.Segment(text); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			spans := seg.TextSpans(text)
			if len(spans) != len(tt.want) {
				t.Fatalf("got %d spans, want %d", len(spans), len(tt.want))
			}
			end := 0
			for i, span := range spans {
				if span.Start != end || span.Sentence != tt.want[i] || strings.TrimSpace(text[span.Start:span.End]) != tt.want[i] {
					t.Fatalf("unexpected span %d: %+v", i, span)
				}
				end = span.End
			}
			if end != len(text) {
				t.Fatalf("last span ends at %d, want %d", end, len(text))
			}
		})
	}
}

func TestSplitLongQuotesPreservesShortQuotes(t *testing.T) {
	const short = `He said "Stop. Wait." and left.`
	text := short + ` "We started. ` + strings.Repeat("Sales grew. ", 100) + `We finished."`
	seg := sentencizer.NewSegmenter("en", sentencizer.SplitLongQuotes(100))
	got := seg.Segment(text)
	if len(got) != 103 || got[0] != short || got[1] != `"We started.` || got[len(got)-1] != `We finished."` {
		t.Fatalf("unexpected sentences: %q", got)
	}
}

func TestSplitLongSingleQuotes(t *testing.T) {
	for _, quote := range []string{"'We started. We finished.'", "‘We started. We finished.’"} {
		text := "She said " + quote + " and left."
		for _, limit := range []int{0, len(quote), len(quote) - 1} {
			got := sentencizer.NewSegmenter("en", sentencizer.SplitLongQuotes(limit)).Segment(text)
			want := []string{text}
			if limit == len(quote)-1 {
				want = strings.SplitN(text, ". ", 2)
				want[0] += "."
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("limit %d got %q, want %q", limit, got, want)
			}
		}
	}
}
