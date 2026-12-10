package trail

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type Gutter string

const (
	GutterNumbered Gutter = "numbered"
	GutterGrep     Gutter = "grep"
)

const (
	LangGitLog  = "gitlog"
	LangTestLog = "testlog"
	LangLogs    = "logs"
	LangPaths   = "paths"

	langDiff     = "diff"
	langJSON     = "json"
	langMarkdown = "markdown"
)

type contentHint struct {
	Lang, Path string
	Gutter     Gutter
	Weak       bool
}

func (h contentHint) known() bool { return h.Lang != "" || h.Path != "" || h.Gutter != "" }

var leadingAssignment = regexp.MustCompile(`^\w+=(\$\([^)]*\)|'[^']*'|"[^"]*"|\S*)\s+`)

var ignoredCommands = map[string]bool{
	"echo": true, "printf": true, "cd": true, "export": true, "mkdir": true, "set": true, "source": true, "pushd": true, "popd": true,
	"true": true, "sleep": true, "rm": true, "cp": true, "mv": true, "touch": true, "chmod": true, "ln": true, "git add": true,
}

var passThroughFilters = map[string]bool{"head": true, "tail": true, "sort": true, "uniq": true, "grep": true, "rg": true, "less": true, "cat": true, "tee": true, "sed": true}

var commandRules = map[string]func(args []string) contentHint{
	"cat":        catHint,
	"head":       fileArgumentHint,
	"tail":       fileArgumentHint,
	"sed":        fileArgumentHint,
	"less":       fileArgumentHint,
	"nl":         numbered(fileArgumentHint),
	"node":       nodeHint,
	"grep":       grepHint,
	"egrep":      grepHint,
	"rg":         grepHint,
	"ag":         grepHint,
	"git grep":   grepHint,
	"git diff":   gitDiffHint,
	"git show":   gitDiffHint,
	"git log":    fixedHint(LangGitLog),
	"git status": fixedHint(LangGitLog),
	"git branch": fixedHint(LangGitLog),
	"git reflog": fixedHint(LangGitLog),
	"git commit": fixedHint(LangGitLog),
	"git push":   fixedHint(LangGitLog),
	"git pull":   fixedHint(LangGitLog),
	"git fetch":  fixedHint(LangGitLog),
	"git merge":  fixedHint(LangGitLog),
	"git rebase": fixedHint(LangGitLog),
	"git stash":  fixedHint(LangGitLog),
	"ls":         fixedHint(LangPaths),
	"find":       fixedHint(LangPaths),
	"fd":         fixedHint(LangPaths),
	"tree":       fixedHint(LangPaths),
	"pytest":     fixedHint(LangTestLog),
	"vitest":     fixedHint(LangTestLog),
	"jest":       fixedHint(LangTestLog),
	"gotestsum":  fixedHint(LangTestLog),
	"journalctl": fixedHint(LangLogs),
}

var toolHints = map[string]func(input json.RawMessage) contentHint{
	"Bash":  bashHint,
	"bash":  bashHint,
	"Read":  readHint,
	"view":  viewHint,
	"Grep":  grepToolHint,
	"grep":  grepToolHint,
	"rg":    grepToolHint,
	"Glob":  pathsHint,
	"glob":  pathsHint,
	"Agent": markdownHint,
	"Task":  markdownHint,
	"task":  markdownHint,
}

func toolHint(name string, input json.RawMessage) contentHint {
	if hint, ok := toolHints[name]; ok {
		return hint(input)
	}
	return contentHint{}
}

func bashHint(input json.RawMessage) contentHint {
	return commandHint(stringArgument(input, "command"))
}

func readHint(input json.RawMessage) contentHint {
	return numbered(pathHint)([]string{stringArgument(input, "file_path")})
}

func viewHint(input json.RawMessage) contentHint {
	return pathHint([]string{stringArgument(input, "path")})
}

const grepContentMode = "content"

func grepToolHint(input json.RawMessage) contentHint {
	if stringArgument(input, "output_mode") != grepContentMode {
		return contentHint{Lang: LangPaths}
	}
	return contentHint{Gutter: GutterGrep}
}

func pathsHint(json.RawMessage) contentHint { return contentHint{Lang: LangPaths} }

func markdownHint(json.RawMessage) contentHint { return contentHint{Lang: langMarkdown} }

func commandHint(command string) contentHint {
	if strings.Contains(command, "<<") {
		return contentHint{}
	}
	var found contentHint
	mixed := false
	for _, stages := range shellSegments(command) {
		words := commandWords(stages[0])
		if len(words) == 0 || ignoredCommands[words[0]] {
			continue
		}
		if name, _ := commandName(words); ignoredCommands[name] {
			continue
		}
		hint := producerHint(stages)
		switch {
		case !hint.known():
			mixed = true
		case !found.known() || found == hint:
			found = hint
		case found.Lang != "" && found.Lang == hint.Lang:
			found = contentHint{Lang: found.Lang}
		default:
			found, mixed = hint, true
		}
	}
	found.Weak = mixed && found.known()
	return found
}

func producerHint(stages []string) contentHint {
	producer := stages[0]
	for i := len(stages) - 1; i > 0; i-- {
		if words := commandWords(stages[i]); len(words) > 0 && !passThroughFilters[words[0]] {
			producer = stages[i]
			break
		}
	}
	words := commandWords(producer)
	if len(words) == 0 {
		return contentHint{}
	}
	name, args := commandName(words)
	if rule, ok := commandRules[name]; ok {
		return rule(args)
	}
	if runsTests(words) {
		return contentHint{Lang: LangTestLog}
	}
	return contentHint{}
}

func commandName(words []string) (string, []string) {
	if words[0] != "git" {
		return words[0], words[1:]
	}
	for i := 1; i < len(words); i++ {
		switch {
		case words[i] == "-C" || words[i] == "-c":
			i++
		case !strings.HasPrefix(words[i], "-"):
			return "git " + words[i], words[i+1:]
		}
	}
	return "git", nil
}

func nodeHint(args []string) contentHint {
	if slices.Contains(args, "--test") {
		return contentHint{Lang: LangTestLog}
	}
	return contentHint{}
}

func runsTests(words []string) bool {
	for _, word := range words[1:min(len(words), 3)] {
		if strings.HasPrefix(word, "test") || strings.HasPrefix(word, "check") {
			return true
		}
	}
	return false
}

func commandWords(stage string) []string {
	stage = strings.TrimSpace(stage)
	for {
		rest := leadingAssignment.ReplaceAllString(stage, "")
		if rest == stage {
			break
		}
		stage = rest
	}
	return strings.Fields(stage)
}

func fixedHint(lang string) func([]string) contentHint {
	return func([]string) contentHint { return contentHint{Lang: lang} }
}

var summaryFlags = []string{"--stat", "--shortstat", "--numstat", "--name-only", "--name-status", "--oneline"}

func gitDiffHint(args []string) contentHint {
	for _, arg := range args {
		if slices.Contains(summaryFlags, strings.SplitN(arg, "=", 2)[0]) {
			return contentHint{Lang: LangGitLog}
		}
	}
	return contentHint{Lang: langDiff}
}

var fileListFlags = []string{"-l", "-L", "-c", "--count", "--files", "--files-with-matches", "--files-without-match"}

func grepHint(args []string) contentHint {
	if slices.ContainsFunc(args, func(arg string) bool { return slices.Contains(fileListFlags, arg) }) {
		return contentHint{Lang: LangPaths}
	}
	hint := fileArgumentHint(args)
	hint.Gutter = GutterGrep
	return hint
}

func catHint(args []string) contentHint {
	if slices.Contains(args, "-n") {
		return numbered(fileArgumentHint)(args)
	}
	return fileArgumentHint(args)
}

func fileArgumentHint(args []string) contentHint {
	var paths []string
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") || strings.ContainsAny(arg, "<>&") {
			continue
		}
		if path := strings.Trim(arg, `'"`); filepath.Ext(path) != "" {
			paths = append(paths, path)
		}
	}
	return pathHint(paths)
}

func pathHint(paths []string) contentHint {
	var hint contentHint
	for _, path := range paths {
		next := contentHint{Lang: extensionLang(path), Path: path}
		if path == "" || (hint.known() && next.Lang != hint.Lang) {
			return contentHint{}
		}
		hint = next
	}
	return hint
}

func extensionLang(path string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func numbered(hint func([]string) contentHint) func([]string) contentHint {
	return func(args []string) contentHint {
		found := hint(args)
		if found.known() {
			found.Gutter = GutterNumbered
		}
		return found
	}
}

func stringArgument(input json.RawMessage, key string) string {
	var arguments map[string]json.RawMessage
	if json.Unmarshal(input, &arguments) != nil {
		return ""
	}
	var value string
	_ = json.Unmarshal(arguments[key], &value)
	return value
}
