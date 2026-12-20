package main

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// search ranks commands by how well every query term matches, then by personal usage.
func search(cs []Command, query string, usage map[string]int) []Command {
	terms := strings.Fields(strings.ToLower(query))
	wordStart := make([]*regexp.Regexp, len(terms))
	for i, t := range terms {
		wordStart[i] = regexp.MustCompile(`(^|[^\pL\pN])` + regexp.QuoteMeta(t))
	}
	type hit struct {
		c     Command
		score int
	}
	var hits []hit
	for _, c := range cs {
		hay := strings.ToLower(strings.Join([]string{c.Tech, c.Cmd, c.Desc, strings.Join(c.Tags, " "), c.Note}, " "))
		words := strings.FieldsFunc(hay, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		score := 0
		for i, t := range terms {
			s := termScore(strings.ToLower(c.Tech), hay, words, t, wordStart[i])
			if s == 0 {
				score = -1
				break
			}
			score += s
		}
		if score < 0 {
			continue
		}
		score += 3 * min(usage[key(c)], 10)
		if c.Mine {
			score += 5
		}
		hits = append(hits, hit{c, score})
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score })
	out := make([]Command, len(hits))
	for i, h := range hits {
		out[i] = h.c
	}
	return out
}

func termScore(tech, hay string, words []string, t string, wordStart *regexp.Regexp) int {
	switch {
	case tech == t:
		return 10
	case wordStart.MatchString(hay):
		return 7 // starts a word
	case strings.Contains(hay, t):
		return 5
	}
	for _, w := range words {
		if len(t) >= 3 && isSubsequence(t, w) {
			return 1 // typo-tolerant: "rebse" finds "rebase"
		}
	}
	return 0
}

func isSubsequence(sub, s string) bool {
	want := []rune(sub)
	i := 0
	for _, r := range s {
		if i < len(want) && want[i] == r {
			i++
		}
	}
	return i == len(want)
}

var dangerRe = regexp.MustCompile(`(?i)` + strings.Join([]string{
	`\brm\s+(-\S*[rf]|--recursive|--force)`,
	`--force\b`,
	`\bpush\s+.*-f\b`,
	`\breset\s+--hard\b`,
	`\bclean\s+-\S*f`,
	`\bdrop\s+(table|database|schema|index)\b`,
	`\btruncate\b`,
	`\bdelete\s+from\b`,
	`\bmkfs\b`,
	`\bdd\s+if=`,
	`\bchmod\s+-R\s+777\b`,
	`\b(system|volume|image|container)\s+prune\b`,
	`\bkubectl\s+delete\b`,
	`\.drop(Database)?\(`,
	`\.delete(One|Many)\(`,
	`\bupdateMany\(\s*\{\s*\}`,
	`\bmongorestore\b.*--drop\b`,
	`\bcompose\s+down\b.*\s-v\b`,
	`\bterraform\s+destroy\b`,
}, "|"))

// isDangerous flags commands that can destroy data or history.
func isDangerous(cmd string) bool { return dangerRe.MatchString(cmd) }
