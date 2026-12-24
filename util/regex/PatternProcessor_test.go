package regex_test

import (
	"strings"
	"testing"

	"github.com/go-jang/go/util/regex"
	"github.com/stretchr/testify/require"
)

func TestPatternProcessorIdentity(t *testing.T) {
	processor := regex.PatternProcessorOf(`\w+`)

	require.Equal(t, " Hello World! ", processor.Process(" Hello World! "))
	require.Equal(t, "123", processor.Process("123"))
	require.Equal(t, "!!!", processor.Process("!!!"))
	require.Equal(t, "", processor.Process(""))
}

func Test_PatternProcessor_Process(t *testing.T) {
	processor := regex.PatternProcessorOf("\\w+")
	processor.OverrideResolve(func(match *regex.Match,
		super func(*regex.Match) any) any {

		switch match.Expr() {
		case "World":
			return "Mike"
		default:
			return match.Expr()
		}
	})

	require.Equal(t, " Hello Mike! ", processor.Process(" Hello World! "))
}

func TestPatternProcessorRecursive(test *testing.T) {
	values := map[string]string{
		"a": "${b}",
		"b": "${c}",
		"c": "resolved",
	}

	processor := regex.PatternProcessorOf(`\$\{(?P<key>[^}]+)\}`)
	processor.OverrideResolve(func(match *regex.Match, super func(*regex.Match) any) any {
		return values[match.NamedGroup("key").Value()]
	})

	require.Equal(test, "resolved", processor.Process("${a}"))
}

func TestPatternProcessorRecursiveCycle(test *testing.T) {
	values := map[string]string{
		"a": "${b}",
		"b": "${a}",
	}

	processor := regex.PatternProcessorOf(`\$\{(?P<key>[^}]+)\}`)
	processor.OverrideResolve(func(match *regex.Match, super func(*regex.Match) any) any {
		return values[match.NamedGroup("key").Value()]
	})

	require.Panics(test, func() {
		processor.Process("${a}")
	})
}

func TestPatternProcessorUnmatched(t *testing.T) {
	processor := regex.PatternProcessorOf(`"[^"]*"`)
	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		return strings.ToUpper(snippet)
	})

	require.Equal(t, `HELLO "World" HELLO`, processor.Process(`hello "World" hello`))
	require.Equal(t, `HELLO`, processor.Process(`hello`))
	require.Equal(t, `"hello"`, processor.Process(`"hello"`))
	require.Equal(t, `"hello" "world"`, processor.Process(`"hello" "world"`))
	require.Equal(t, ``, processor.Process(``))
}

func TestPatternProcessorMatchedAndUnmatched(t *testing.T) {
	processor := regex.PatternProcessorOf(`\w+`)
	processor.OverrideResolve(func(match *regex.Match, super func(*regex.Match) any) any {
		return strings.ToUpper(match.Expr())
	})
	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		return strings.ReplaceAll(snippet, " ", "_")
	})

	require.Equal(t, "_HELLO_WORLD!_", processor.Process(" Hello World! "))
}

func TestPatternProcessorUnmatchedRecursive(t *testing.T) {
	processor := regex.PatternProcessorOf(`"[^"]*"`)
	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		switch snippet {
		case "a":
			return "b"
		case "b":
			return "c"
		case "c":
			return "resolved"
		default:
			return super(snippet)
		}
	})

	require.Equal(t, "resolved", processor.Process("a"))
	require.Equal(t, `resolved"a"resolved`, processor.Process(`a"a"a`))

	require.Equal(t, "b", processor.ProcessRecursive("a", false))
	require.Equal(t, `b"a"b`, processor.ProcessRecursive(`a"a"a`, false))
}

func TestPatternProcessorUnmatchedRecursiveCycle(t *testing.T) {
	processor := regex.PatternProcessorOf(`"[^"]*"`)
	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		switch snippet {
		case "a":
			return "b"
		case "b":
			return "a"
		default:
			return super(snippet)
		}
	})

	require.Panics(t, func() {
		processor.Process("a")
	})
}

func TestPatternProcessorNonStringResult(t *testing.T) {
	processor := regex.PatternProcessorOf(`\$\{value\}`)
	processor.OverrideResolve(func(match *regex.Match, super func(*regex.Match) any) any {
		return 42
	})

	require.Equal(t, 42, processor.Process("${value}"))
	require.Equal(t, "Value: 42", processor.Process("Value: ${value}"))
	require.Equal(t, "42 42", processor.Process("${value} ${value}"))
}

func TestPatternProcessorOverrideUnmatched(t *testing.T) {
	processor := regex.PatternProcessorOf(`"[^"]*"`)

	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		return strings.ToUpper(super(snippet))
	})

	processor.OverrideResolveUnmatched(func(snippet string, super func(string) string) string {
		return strings.ReplaceAll(super(snippet), " ", "_")
	})

	require.Equal(t, `HELLO_"World"_HELLO`, processor.Process(`hello "World" hello`))
}
