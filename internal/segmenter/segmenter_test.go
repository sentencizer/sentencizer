package segmenter

import (
	"reflect"
	"strings"
	"testing"
)

func TestSentenceByteSpans(t *testing.T) {
	sg := new(Segmenter)
	for _, tc := range []struct {
		name, text string
		sentences  []string
		want       []TextSpan
	}{
		{"repeated with whitespace", "Go.\r\nGo.\t\fGo.", []string{"Go.", "Go.", "Go."},
			[]TextSpan{{0, 5, "Go."}, {5, 10, "Go."}, {10, 13, "Go."}}},
		{"UTF-8 and skipped text", "é.\u00a0$3. 😀", []string{"é.", "missing", "$3.", "😀"},
			[]TextSpan{{0, 3, "é."}, {5, 9, "$3."}, {9, 13, "😀"}}},
		{"overlap with prior span", "ababa", []string{"ab", "aba"},
			[]TextSpan{{0, 2, "ab"}, {0, 3, "aba"}}},
		{"non-overlapping regex matches", "aaaaa", []string{"aa", "aa", "aa"},
			[]TextSpan{{0, 2, "aa"}, {2, 4, "aa"}}},
		{"empty and literal metacharacters", "  [x]+?", []string{"", "[x]+?"},
			[]TextSpan{{0, 2, ""}, {2, 7, "[x]+?"}}},
		{"invalid source byte", "\xff. ", []string{"�."}, []TextSpan{{0, 3, "�."}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sg.sentencesWithCharSpans(tc.sentences, tc.text); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func BenchmarkRepeatedSentenceSpans(b *testing.B) {
	const sentence = "Our plan is to improve prices."
	text := strings.Repeat(sentence+" ", 1000)
	sentences := make([]string, 1000)
	for i := range sentences {
		sentences[i] = sentence
	}
	sg := new(Segmenter)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sg.sentencesWithCharSpans(sentences, text)
	}
}
