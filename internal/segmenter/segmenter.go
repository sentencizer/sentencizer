package segmenter

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sentencizer/sentencizer/internal/processor"
)

type Segmenter struct {
	cfg       *processor.Config
	processor Processor
	cleaner   Cleaner
}

type Processor interface {
	Process(text string) []string
}

type Cleaner interface {
	Clean(text string) string
}

type TextSpan struct {
	Start    int
	End      int
	Sentence string
}

func (sg *Segmenter) Segment(text string) []string {
	if len(text) == 0 {
		return nil
	}
	if sg.cleaner != nil {
		text = sg.cleaner.Clean(text)
	}
	postProcessedSents := sg.processor.Process(text)
	if sg.cleaner != nil {
		return postProcessedSents
	}
	spans := sg.sentencesWithCharSpans(postProcessedSents, text)
	var sentences []string
	for _, span := range spans {
		sentences = append(sentences, span.Sentence)
	}
	return sentences
}

func (sg *Segmenter) TextSpans(text string) []TextSpan {
	if len(text) == 0 {
		return nil
	}
	postProcessedSents := sg.processor.Process(text)
	return sg.sentencesWithCharSpans(postProcessedSents, text)
}

func (sg *Segmenter) sentencesWithCharSpans(sentences []string, original string) []TextSpan {
	var spans []TextSpan
	valid := utf8.ValidString(original)
	after := 0
	for _, sent := range sentences {
		if span, ok := sentenceSpan(original, sent, after, valid); ok {
			spans = append(spans, span)
			after = span.End
		}
	}
	return spans
}

// sentenceSpan finds the first match whose end is strictly after the previous
// span. The offsets include trailing ASCII whitespace, as in the original regex.
func sentenceSpan(original, sent string, after int, validUTF8 bool) (TextSpan, bool) {
	if validUTF8 && sent != "" && utf8.ValidString(sent) {
		// The previous span includes all following whitespace. Any match
		// extending beyond it must start at or after this byte.
		from := after - len(sent) + 1
		if from < 0 {
			from = 0
		}
		i := strings.Index(original[from:], sent)
		if i < 0 {
			return TextSpan{}, false
		}
		start := from + i
		if start >= after {
			tail := strings.TrimLeft(original[start+len(sent):], " \t\n\f\r")
			return TextSpan{Start: start, End: len(original) - len(tail), Sentence: sent}, true
		}
	}
	// Overlaps depend on the regex engine's earlier non-overlapping
	// matches. Preserve those semantics, including empty or invalid input.
	re := regexp.MustCompile(regexp.QuoteMeta(sent) + `\s*`)
	for _, match := range re.FindAllStringIndex(original, -1) {
		if match[1] > after {
			return TextSpan{Start: match[0], End: match[1], Sentence: sent}, true
		}
	}
	return TextSpan{}, false
}

type Params struct {
	MaxQuoteBytes int
	Config        *processor.Config
	Processor     Processor
	Cleaner       Cleaner
}

func NewSegmenter(params *Params) *Segmenter {
	return &Segmenter{
		cfg:       params.Config,
		processor: params.Processor,
		cleaner:   params.Cleaner,
	}
}
