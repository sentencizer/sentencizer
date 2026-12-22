package replacer

import (
	"regexp"
	"strings"

	"github.com/sentencizer/sentencizer/internal/processor"
)

var (
	singleQuoteSpaceRegex = regexp.MustCompile(`'\s`)
	// Rubular: http://rubular.com/r/2YFrKWQUYi
	betweenSingleQuotesRegex = regexp.MustCompile(`(\s)'(?:[^']|'[a-zA-Z])*'`)
	decadeApostropheRegex    = regexp.MustCompile(`^\s'[0-9]{2}\b`)
	// Rubular: http://rubular.com/r/mXf8cW025o
	wordWithLeadingApostropheRegex = regexp.MustCompile(`(\s)'(?:[^']|'[a-zA-Z])*'\S`)

	betweenSingleQuoteSlantedRegex = regexp.MustCompile(`(\s)‘(?:[^’]|’[a-zA-Z])*’`)
	// https://regex101.com/r/r6I1bW/1
	// https://stackoverflow.com/questions/13577372/do-python-regular-expressions-have-an-equivalent-to-rubys-atomic-grouping?noredirect=1&lq=1
	betweenDoubleQuotesRegex = regexp.MustCompile(`"([^"\\]|\\.)*"`)

	// Rubular: http://rubular.com/r/WX4AvnZvlX
	betweenSquareBracketsRegex = regexp.MustCompile(`\[([^]\\]+|\\.)*]`)

	// Rubular: http://rubular.com/r/6tTityPflI
	betweenParensRegex = regexp.MustCompile(`\(([^()\\]+|\\{2}|\\.)*\)`)

	// Rubular: http://rubular.com/r/x6s4PZK8jc
	betweenQuoteArrowRegex = regexp.MustCompile(`«([^»\\]+|\\{2}|\\.)*»`)

	// Rubular: http://rubular.com/r/jTtDKfjxzr
	betweenEmDashesRegex = regexp.MustCompile(`--([^--]*)--`)

	// Rubular: http://rubular.com/r/JbAIpKdlSq
	betweenQuoteSlantedRegex = regexp.MustCompile(`“([^”\\]+|\\{2}|\\.)*”`)
)

type BetweenPunctuation struct {
	punctuationReplacer Punctuation
}

func NewBetweenPunctuation(pr Punctuation) BetweenPunctuation {
	return BetweenPunctuation{
		punctuationReplacer: pr,
	}
}

func (b BetweenPunctuation) Replace(text string, maxQuoteBytes int) string {
	protect := b.quoteReplacer(processor.PunctuationMatchTypeNone, maxQuoteBytes)
	text = b.punctuationBetweenSingleQuotes(text, maxQuoteBytes)
	text = betweenQuoteSlantedRegex.ReplaceAllStringFunc(text, protect)
	text = betweenDoubleQuotesRegex.ReplaceAllStringFunc(text, protect)
	text = b.punctuationBetweenSquareBrackets(text)
	text = b.punctuationBetweenParens(text)
	text = b.punctuationBetweenQuoteArrow(text)
	text = b.punctuationBetweenEmDashes(text)
	text = betweenSingleQuoteSlantedRegex.ReplaceAllStringFunc(text, protect)
	return text
}

func (b BetweenPunctuation) quoteReplacer(kind processor.PunctuationMatchType, maxBytes int) func(string) string {
	protect := b.punctuationReplacer.ReplaceFunc(kind)
	if maxBytes <= 0 {
		return protect
	}
	return func(match string) string {
		// The single-quote patterns also match the preceding whitespace.
		if len(strings.TrimLeft(match, whiteSpace)) <= maxBytes {
			return protect(match)
		}
		// Keep punctuation next to the closing quote attached to it.
		body := strings.TrimRight(match, ".!?。．！？\"”'’")
		return body + protect(match[len(body):])
	}
}

func (b BetweenPunctuation) punctuationBetweenEmDashes(text string) string {
	return betweenEmDashesRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
}

func (b BetweenPunctuation) punctuationBetweenQuoteArrow(text string) string {
	return betweenQuoteArrowRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
}

func (b BetweenPunctuation) punctuationBetweenParens(text string) string {
	return betweenParensRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
}

func (b BetweenPunctuation) punctuationBetweenSquareBrackets(text string) string {
	return betweenSquareBracketsRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
}

func (b BetweenPunctuation) punctuationBetweenSingleQuotes(text string, maxQuoteBytes int) string {
	if wordWithLeadingApostropheRegex.MatchString(text) && !singleQuoteSpaceRegex.MatchString(text) {
		return text
	}
	replacePunctuation := b.quoteReplacer(processor.PunctuationMatchTypeSingle, maxQuoteBytes)
	return betweenSingleQuotesRegex.ReplaceAllStringFunc(
		text, func(match string) string {
			// A decade apostrophe is not an opening quotation mark. Treating it as
			// one can pair it with a distant contraction and protect a large block
			// of sentence-ending punctuation from segmentation.
			if decadeApostropheRegex.MatchString(match) {
				return match
			}
			return replacePunctuation(match)
		})
}
