package tui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/rubentanahara/agent-trail/internal/trail"
)

func init() {
	for _, lexer := range []chroma.Lexer{gitLogLexer(), testLogLexer(), logsLexer(), pathsLexer()} {
		lexers.Register(lexer)
	}
}

var plainText = []chroma.Rule{
	{Pattern: `[^\S\n]+`, Type: chroma.Text},
	{Pattern: `\w+`, Type: chroma.Text},
	{Pattern: `\n`, Type: chroma.Text},
	{Pattern: `.`, Type: chroma.Text},
}

func outputLexer(name string, filenames []string, rules ...chroma.Rule) chroma.Lexer {
	config := &chroma.Config{Name: name, Aliases: []string{name}, Filenames: filenames}
	return chroma.MustNewLexer(config, func() chroma.Rules {
		return chroma.Rules{"root": append(rules, plainText...)}
	})
}

func gitLogLexer() chroma.Lexer {
	return outputLexer(trail.LangGitLog, nil,
		chroma.Rule{Pattern: `^(## )(\S+?)(\.\.\.)(\S+)`, Type: chroma.ByGroups(chroma.Comment, chroma.NameTag, chroma.Punctuation, chroma.NameTag)},
		chroma.Rule{Pattern: `^(## )(\S+)`, Type: chroma.ByGroups(chroma.Comment, chroma.NameTag)},
		chroma.Rule{Pattern: `^\?\? .*$`, Type: chroma.Comment},
		chroma.Rule{Pattern: `^[ MADRCU]{2} `, Type: chroma.Keyword},
		chroma.Rule{Pattern: `^(commit )([0-9a-f]{7,40})`, Type: chroma.ByGroups(chroma.Keyword, chroma.LiteralNumber)},
		chroma.Rule{Pattern: `^(Author:|AuthorDate:|Commit:|CommitDate:|Date:|Merge:)(.*)$`, Type: chroma.ByGroups(chroma.Keyword, chroma.Comment)},
		chroma.Rule{Pattern: `^\*? *[0-9a-f]{7,40}\b`, Type: chroma.LiteralNumber},
		chroma.Rule{Pattern: `\((HEAD -> |tag: |origin/)[^)]*\)`, Type: chroma.NameTag},
		chroma.Rule{Pattern: `\b(feat|fix|docs|chore|refactor|test|perf|build|ci|style|revert)(\([^)]*\))?(!)?(:)`, Type: chroma.ByGroups(chroma.Keyword, chroma.NameClass, chroma.GenericDeleted, chroma.Punctuation)},
		chroma.Rule{Pattern: `\(#\d+\)`, Type: chroma.LiteralNumber},
		chroma.Rule{Pattern: `(\|\s+)(\d+)( )(\+*)(-*)$`, Type: chroma.ByGroups(chroma.Punctuation, chroma.LiteralNumber, chroma.Text, chroma.GenericInserted, chroma.GenericDeleted)},
		chroma.Rule{Pattern: `\d+ insertions?\(\+\)`, Type: chroma.GenericInserted},
		chroma.Rule{Pattern: `\d+ deletions?\(-\)`, Type: chroma.GenericDeleted},
	)
}

func testLogLexer() chroma.Lexer {
	return outputLexer(trail.LangTestLog, nil,
		chroma.Rule{Pattern: `^(=== (RUN|PAUSE|CONT|NAME)|--- RUN)\b.*$`, Type: chroma.Comment},
		chroma.Rule{Pattern: `[✓✔√]`, Type: chroma.GenericInserted},
		chroma.Rule{Pattern: `[✗✘×✖]`, Type: chroma.GenericDeleted},
		chroma.Rule{Pattern: `(?i)\b(pass(ed|es)?|ok|succeeded|success)\b`, Type: chroma.GenericInserted},
		chroma.Rule{Pattern: `(?i)\b(fail(ed|s|ure|ures)?|errors?|panic)\b`, Type: chroma.GenericDeleted},
		chroma.Rule{Pattern: `(?i)\b(skip(ped|s)?|todo|pending)\b`, Type: chroma.LiteralString},
		chroma.Rule{Pattern: `\b\d+(\.\d+)?(ms|s|m)\b`, Type: chroma.Comment},
	)
}

func logsLexer() chroma.Lexer {
	return outputLexer(trail.LangLogs, []string{"*.log"},
		chroma.Rule{Pattern: `\d{4}-\d\d-\d\d[T ]\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:?\d\d)?`, Type: chroma.LiteralDate},
		chroma.Rule{Pattern: `\b(ERROR|ERR|FATAL|CRIT|CRITICAL|error|fatal|fail|crit)\b:?`, Type: chroma.GenericDeleted},
		chroma.Rule{Pattern: `\b(WARN|WARNING|warn|warning)\b:?`, Type: chroma.LiteralString},
		chroma.Rule{Pattern: `\b(INFO|info)\b:?`, Type: chroma.Keyword},
		chroma.Rule{Pattern: `\b(DEBUG|TRACE|debug|dbug|trace|trce)\b:?`, Type: chroma.Comment},
		chroma.Rule{Pattern: `https?://\S+`, Type: chroma.NameAttribute},
		chroma.Rule{Pattern: `'[^'\n]*'`, Type: chroma.LiteralString},
	)
}

func pathsLexer() chroma.Lexer {
	return outputLexer(trail.LangPaths, nil,
		chroma.Rule{Pattern: `^\S.*/$`, Type: chroma.Keyword},
		chroma.Rule{Pattern: `^(\S[^\n]*/)([^/\n]+)$`, Type: chroma.ByGroups(chroma.Comment, chroma.Text)},
	)
}
