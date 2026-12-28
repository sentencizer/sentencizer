package replacer

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sentencizer/sentencizer/internal/processor"
)

type AbbreviationReplacer struct {
	cfg *processor.Config
}

func (a AbbreviationReplacer) Replace(text string) string {
	abbr := a.cfg.Abbreviation
	text = abbr.PossessiveAbbreviationRule.Apply(text)
	text = abbr.KommanditgesellschaftRule.Apply(text)
	text = abbr.SingleLetterAbbreviationRules.Apply(text)

	abbrHandledTextBuf := bytes.NewBuffer(nil)
	// split by \r without removing it.
	for i, line := range strings.Split(text, "\r") {
		if i > 0 {
			abbrHandledTextBuf.WriteString("\r")
		}
		s := a.SearchForAbbreviationsInString(line)
		abbrHandledTextBuf.WriteString(s)
	}
	text = abbrHandledTextBuf.String()
	text = a.ReplaceMultiPeriodAbbreviations(text)
	text = abbr.AmPmRules.Apply(text)
	text = a.ReplaceAbbreviationAsSentenceBoundary(text)
	return text
}

func (a AbbreviationReplacer) ReplaceAbbreviationAsSentenceBoundary(text string) string {
	var ss []string
	for _, s := range a.cfg.SentenceStarters {
		ss = append(ss, fmt.Sprintf(`(\s%s\s)`, s))
	}
	sentenceStarters := strings.Join(ss, "|")
	re := regexp.MustCompile(fmt.Sprintf(`(U∯S|U\.S|U∯K|E∯U|E\.U|U∯S∯A|U\.S\.A|I|i\.v|I\.V)∯(%s)`, sentenceStarters))
	text = re.ReplaceAllString(text, "$1.$2")
	return text
}

func (a AbbreviationReplacer) ReplaceMultiPeriodAbbreviations(text string) string {
	mpaReplaceFn := func(match string) string {
		return strings.ReplaceAll(match, ".", "∯")
	}
	text = a.cfg.MultiPeriodAbbreviation.ReplaceAllStringFunc(text, mpaReplaceFn)
	return text
}

func (a AbbreviationReplacer) SearchForAbbreviationsInString(text string) string {
	lowered := strings.ToLower(text)
	// Ordinary words such as "is" and prefixes such as "p" are very
	// common. A literal abbreviation can only replace a following period.
	// Keep the original path for Unicode case folding and custom rules.
	builtIn := a.cfg.Abbreviation.ReplacePeriodOfAbbrFn == nil
	ascii := strings.IndexFunc(text, func(r rune) bool { return r >= utf8.RuneSelf }) < 0
	for _, abbr := range a.cfg.Abbreviation.Abbreviations {
		stripped := strings.TrimSpace(abbr)
		if !strings.Contains(lowered, stripped) {
			continue
		}

		escaped := regexp.QuoteMeta(stripped)
		// The replacement routines also trim leading spaces, even on a miss.
		if builtIn && ascii && escaped == stripped && !strings.HasPrefix(text, " ") &&
			!strings.Contains(lowered, stripped+".") {
			continue
		}
		re := regexp.MustCompile(fmt.Sprintf(`(?i)(^|\s|\r|\n)%s`, stripped))
		matches := re.FindAllString(text, -1)
		if len(matches) == 0 {
			continue
		}

		reNextWord := regexp.MustCompile(fmt.Sprintf(`(?i)%s[ ](.{1})`, escaped))
		nextWordMatches := reNextWord.FindAllStringSubmatch(text, -1)
		// Each replacement scans the entire line. Once it makes no change,
		// another identical scan is redundant until a different rule edits
		// the line. An uppercase next word skips only that occurrence.
		unchanged := make(map[string]bool)
		for i, match := range matches {
			if unchanged[match] {
				continue
			}
			lower := strings.ToLower(strings.TrimSpace(match))
			prePositive := a.cfg.Abbreviation.IsPrePositive(lower)
			if !prePositive && i < len(nextWordMatches) {
				char := nextWordMatches[i][1]
				if strings.ToUpper(char) == char {
					continue
				}
			}
			var next string
			switch {
			case prePositive:
				next = a.ReplacePrePositiveAbbr(text, match)
			case a.cfg.Abbreviation.IsNumber(lower):
				next = a.ReplacePreNumberAbbr(text, match)
			default:
				next = a.ReplacePeriodOfAbbr(text, match)
			}
			if next != text {
				text = next
				unchanged = make(map[string]bool)
			} else if builtIn {
				unchanged[match] = true
			}
		}
	}
	return text
}

func (a AbbreviationReplacer) ReplacePrePositiveAbbr(text, abbr string) string {
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(?i)(\s%s)\.(\s|:\d+)`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")
	return strings.TrimLeft(text, " ")
}

func (a AbbreviationReplacer) ReplacePreNumberAbbr(text, abbr string) string {
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(?i)(\s%s)\.(\s\d|\s+\()`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")[1:]
	return strings.TrimLeft(text, " ")
}

func (a AbbreviationReplacer) ReplacePeriodOfAbbr(text, abbr string) string {
	if a.cfg.Abbreviation.ReplacePeriodOfAbbrFn != nil {
		return a.cfg.Abbreviation.ReplacePeriodOfAbbrFn(text, abbr)
	}
	// prepend a space to avoid needing another regex for start of string
	text = " " + text
	stripped := strings.TrimSpace(abbr)
	re := regexp.MustCompile(fmt.Sprintf(`(\s%s)\.((\.|\:|-|\?|,)|(\s([a-z]|I\s|I'm|I'll|\d|\()))`, stripped))
	text = re.ReplaceAllString(text, "$1∯$2")[1:]
	return strings.TrimLeft(text, " ")
}

func NewAbbreviationReplacer(cfg *processor.Config) AbbreviationReplacer {
	return AbbreviationReplacer{cfg: cfg}
}

var _ processor.AbbreviationReplacer = (*AbbreviationReplacer)(nil)
