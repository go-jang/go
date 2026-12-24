package regex

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/go-errr/go/err"
	"github.com/go-jang/go/lang"
)

type PatternProcessor struct {
	regexp           *regexp.Regexp
	resolve          func(*Match) any
	resolveUnmatched func(string) string
}

func PatternProcessorOf(pattern string) *PatternProcessor {
	return &PatternProcessor{
		regexp:           regexp.MustCompile(lang.If(strings.HasPrefix(pattern, "(?"), pattern, "(?ms)"+pattern)),
		resolve:          func(match *Match) any { return match.Expr() },
		resolveUnmatched: func(snippet string) string { return snippet },
	}
}

func (this *PatternProcessor) Process(str string) any {
	return this.ProcessRecursive(str, true)
}

func (this *PatternProcessor) ProcessRecursive(str string, recursive bool) any {
	if str == "" {
		return str
	}
	resolved := str
	seen := make(map[string]bool)
	for {
		if seen[resolved] {
			panic(err.NewIllegalStateException(fmt.Sprintf("Recursive pattern processing cycle detected: %s", resolved)))
		}
		seen[resolved] = true
		var sb strings.Builder
		before := resolved
		matched := this.regexp.FindAllStringSubmatchIndex(resolved, -1)
		offset := 0
		for _, match := range matched {
			if offset < match[0] {
				sb.WriteString(this.resolveUnmatched(resolved[offset:match[0]]))
			}
			regexMatch := MatchOf(this.regexp, resolved, match)
			value := this.resolve(regexMatch)
			if _, ok := value.(string); !ok && len(matched) == 1 && len(regexMatch.Expr()) == len(resolved) {
				return value
			}
			sb.WriteString(fmt.Sprintf("%v", value))
			offset = match[1]
		}
		if offset < len(resolved) {
			sb.WriteString(this.resolveUnmatched(resolved[offset:]))
		}
		resolved = sb.String()
		if !recursive || before == resolved {
			break
		}
	}
	return resolved
}

func (this *PatternProcessor) OverrideResolve(f func(*Match, func(*Match) any) any) {
	super := this.resolve
	this.resolve = func(match *Match) any { return f(match, super) }
}

func (this *PatternProcessor) OverrideResolveUnmatched(f func(string, func(string) string) string) {
	super := this.resolveUnmatched
	this.resolveUnmatched = func(snippet string) string { return f(snippet, super) }
}
