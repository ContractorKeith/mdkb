package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const baselineFile = "scripts/comment-baseline.txt"

var goDirectives = []string{"//go:", "//nolint", "//lint:", "//line ", "//export ", "// Code generated "}

func main() {
	update := flag.Bool("update", false, "lower the baseline to the current counts")
	seed := flag.Bool("seed", false, "write the baseline from scratch (adopting the lint, never to allow new comments)")
	flag.Parse()
	counts, err := countTree(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentlint:", err)
		os.Exit(2)
	}
	baseline, err := readBaseline(baselineFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "commentlint:", err)
		os.Exit(2)
	}
	problems := compare(counts, baseline)
	if *update || *seed {
		var grown []string
		for _, p := range problems {
			if p.grew {
				grown = append(grown, p.message)
			}
		}
		if len(grown) > 0 && !*seed {
			fmt.Fprintln(os.Stderr, strings.Join(grown, "\n"))
			fmt.Fprintln(os.Stderr, "commentlint: -update only lowers the baseline; delete the new comments")
			os.Exit(1)
		}
		if err := writeBaseline(baselineFile, counts); err != nil {
			fmt.Fprintln(os.Stderr, "commentlint:", err)
			os.Exit(2)
		}
		return
	}
	for _, p := range problems {
		fmt.Fprintln(os.Stderr, p.message)
	}
	if len(problems) > 0 {
		fmt.Fprintln(os.Stderr, "commentlint: comments are banned; record decisions in docs/adr (see docs/adr/0001-no-code-comments.md)")
		os.Exit(1)
	}
}

type problem struct {
	message string
	grew    bool
}

func compare(counts, baseline map[string]int) []problem {
	paths := map[string]bool{}
	for p := range counts {
		paths[p] = true
	}
	for p := range baseline {
		paths[p] = true
	}
	var out []problem
	for _, p := range sortedKeys(paths) {
		got, allowed := counts[p], baseline[p]
		switch {
		case got > allowed:
			out = append(out, problem{fmt.Sprintf("%s: %d comments, baseline allows %d", p, got, allowed), true})
		case got < allowed:
			out = append(out, problem{fmt.Sprintf("%s: %d comments, baseline still allows %d; run go run ./scripts/commentlint -update", p, got, allowed), false})
		}
	}
	return out
}

func countTree(root string) (map[string]int, error) {
	counts := map[string]int{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		var n int
		switch filepath.Ext(path) {
		case ".go":
			n, err = countGo(path)
		case ".sh":
			n, err = countShellFile(path)
		default:
			return nil
		}
		if n > 0 {
			counts[filepath.ToSlash(path)] = n
		}
		return err
	})
	return counts, err
}

func countGo(path string) (int, error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, group := range f.Comments {
		for _, c := range group.List {
			if !isGoDirective(c.Text) {
				n++
			}
		}
	}
	return n, nil
}

func isGoDirective(text string) bool {
	for _, prefix := range goDirectives {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

func countShellFile(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return countShell(f)
}

func countShell(r io.Reader) (int, error) {
	n, line := 0, 0
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line++
		text := scanner.Text()
		if line == 1 && strings.HasPrefix(text, "#!") {
			continue
		}
		if i := shellCommentStart(text); i >= 0 && !strings.HasPrefix(text[i:], "# shellcheck ") {
			n++
		}
	}
	return n, scanner.Err()
}

func shellCommentStart(text string) int {
	var quote byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++
			} else if c == quote {
				quote = 0
			}
		case c == '\\':
			i++
		case c == '\'' || c == '"':
			quote = c
		case c == '#' && (i == 0 || text[i-1] == ' ' || text[i-1] == '\t'):
			return i
		}
	}
	return -1
}

func readBaseline(path string) (map[string]int, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	baseline := map[string]int{}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		n, err := strconv.Atoi(fields[len(fields)-1])
		if len(fields) != 2 || err != nil {
			return nil, fmt.Errorf("%s: bad line %q", path, line)
		}
		baseline[fields[0]] = n
	}
	return baseline, nil
}

func writeBaseline(path string, counts map[string]int) error {
	var b strings.Builder
	for _, p := range sortedKeys(counts) {
		fmt.Fprintf(&b, "%s %d\n", p, counts[p])
	}
	return os.WriteFile(path, []byte(b.String()), 0644)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
