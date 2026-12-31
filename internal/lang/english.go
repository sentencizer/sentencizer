package lang

import (
	"regexp"

	"github.com/sentencizer/sentencizer/internal/processor"
	"github.com/sentencizer/sentencizer/internal/rule"
)

func newEnglish() *processor.Config {
	cfg := processor.Standard()
	// Protect the shilling abbreviation in amounts like "£2 10s. for tea",
	// with or without a space before the "s".
	// A capital or line break after the period can still start a sentence.
	shillings := rule.NewRule(regexp.MustCompile(`(\b\d+[ \t]*s)\.([ \t]+[a-z])`), "$1∯$2")
	cfg.Abbreviation.SingleLetterAbbreviationRules = append(cfg.Abbreviation.SingleLetterAbbreviationRules, shillings)
	return cfg
}
