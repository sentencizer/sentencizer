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
	text = b.punctuationBetweenSingleQuotes(text)
	protect := b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone)
	replaceQuote := func(match string) string {
		if maxQuoteBytes <= 0 || len(match) <= maxQuoteBytes {
			return protect(match)
		}
		// Keep punctuation next to the closing quote attached to it.
		body := strings.TrimRight(match, ".!?。．！？\"”")
		return body + protect(match[len(body):])
	}
	text = betweenQuoteSlantedRegex.ReplaceAllStringFunc(text, replaceQuote)
	text = betweenDoubleQuotesRegex.ReplaceAllStringFunc(text, replaceQuote)
	text = b.punctuationBetweenSquareBrackets(text)
	text = b.punctuationBetweenParens(text)
	text = b.punctuationBetweenQuoteArrow(text)
	text = b.punctuationBetweenEmDashes(text)
	text = b.punctuationBetweenSingleQuoteSlanted(text)
	return text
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

func (b BetweenPunctuation) punctuationBetweenSingleQuoteSlanted(text string) string {
	return betweenSingleQuoteSlantedRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
}

func (b BetweenPunctuation) punctuationBetweenSingleQuotes(text string) string {
	if wordWithLeadingApostropheRegex.MatchString(text) && !singleQuoteSpaceRegex.MatchString(text) {
		return text
	}
	replacePunctuation := b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeSingle)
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
