package folder

import (
	"os"
	"slices"
	"strings"
)

// SearchHit is one workspace search match.
type SearchHit struct {
	Entry   *Entry
	Snippet string
	Score   int
}

// Search finds Markdown files under root whose filename, relative path, or
// content matches query (case-insensitive). Empty query returns all files
// ordered by most recently modified.
func Search(root *Entry, query string) []SearchHit {
	files := CollectFiles(root)
	q := strings.TrimSpace(query)
	if q == "" {
		hits := make([]SearchHit, len(files))
		for i, f := range files {
			hits[i] = SearchHit{Entry: f}
		}
		slices.SortFunc(hits, func(a, b SearchHit) int {
			if !a.Entry.ModTime.Equal(b.Entry.ModTime) {
				if a.Entry.ModTime.After(b.Entry.ModTime) {
					return -1
				}
				return 1
			}
			return strings.Compare(strings.ToLower(a.Entry.RelPath), strings.ToLower(b.Entry.RelPath))
		})
		return hits
	}
	lowerQ := strings.ToLower(q)
	terms := strings.Fields(lowerQ)
	var hits []SearchHit
	for _, f := range files {
		nameLower := strings.ToLower(f.DisplayName())
		relLower := strings.ToLower(f.RelPath)
		score := 0
		if nameLower == lowerQ {
			score += 120
		} else if strings.HasPrefix(nameLower, lowerQ) {
			score += 90
		} else if strings.Contains(nameLower, lowerQ) {
			score += 60
		} else if strings.Contains(relLower, lowerQ) {
			score += 40
		} else if fuzzyMatch(nameLower, lowerQ) {
			score += 25
		}

		var snippet string
		if raw, err := os.ReadFile(f.Path); err == nil {
			text := string(raw)
			lowerText := strings.ToLower(text)
			allMatch := true
			firstPos := -1
			for _, term := range terms {
				idx := strings.Index(lowerText, term)
				if idx < 0 {
					allMatch = false
					break
				}
				if firstPos < 0 || idx < firstPos {
					firstPos = idx
				}
			}
			if allMatch && firstPos >= 0 {
				score += 30
				snippet = extractSnippet(text, firstPos)
			}
		}
		if score > 0 {
			hits = append(hits, SearchHit{Entry: f, Snippet: snippet, Score: score})
		}
	}
	slices.SortFunc(hits, func(a, b SearchHit) int {
		if a.Score != b.Score {
			return b.Score - a.Score
		}
		if !a.Entry.ModTime.Equal(b.Entry.ModTime) {
			if a.Entry.ModTime.After(b.Entry.ModTime) {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Entry.RelPath), strings.ToLower(b.Entry.RelPath))
	})
	return hits
}

func fuzzyMatch(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	hr := []rune(haystack)
	nr := []rune(needle)
	i := 0
	for _, r := range hr {
		if r == nr[i] {
			i++
			if i == len(nr) {
				return true
			}
		}
	}
	return false
}

func extractSnippet(text string, byteIdx int) string {
	start := strings.LastIndexByte(text[:byteIdx], '\n') + 1
	end := strings.IndexByte(text[byteIdx:], '\n')
	if end < 0 {
		end = len(text)
	} else {
		end += byteIdx
	}
	line := strings.TrimSpace(text[start:end])
	runes := []rune(line)
	if len(runes) > 96 {
		line = string(runes[:96]) + "…"
	}
	return line
}
