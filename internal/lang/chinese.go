package lang

import (
	"regexp"

	"github.com/sentencizer/sentencizer/internal/processor"
	"github.com/sentencizer/sentencizer/internal/replacer"
)

func newChinese() *processor.Config {
	cfg := processor.Standard()
	punctuationReplacer := replacer.NewPunctuationReplacer()
	cfg.BetweenPunctuationReplacer = &betweenPunctuationReplacerChinese{
		punctuationReplacer: punctuationReplacer,
		betweenPunctuation:  replacer.NewBetweenPunctuation(punctuationReplacer),
	}
	cfg.SentenceStarters = nil
	return cfg
}

var (
	betweenDoubleAngledQuotationMarksZhRegex = regexp.MustCompile(`《([^》\\]+|\\{2}|\\.)*》`)
	punctuationBetweenLBracketsRegex         = regexp.MustCompile(`「([^」\\]+|\\{2}|\\.)*」`)
)

type betweenPunctuationReplacerChinese struct {
	punctuationReplacer replacer.Punctuation
	betweenPunctuation  replacer.BetweenPunctuation
}

func (b *betweenPunctuationReplacerChinese) Replace(text string, maxQuoteBytes int) string {
	text = betweenDoubleAngledQuotationMarksZhRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
	text = punctuationBetweenLBracketsRegex.ReplaceAllStringFunc(
		text, b.punctuationReplacer.ReplaceFunc(processor.PunctuationMatchTypeNone))
	text = b.betweenPunctuation.Replace(text, maxQuoteBytes)
	return text
}

var _ processor.BetweenPunctuationReplacer = (*betweenPunctuationReplacerChinese)(nil)
