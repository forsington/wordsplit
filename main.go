package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"
)

type Result struct {
	Word       string
	Score      int
	Left       string
	Right      string
	LeftValue  int
	RightValue int
	Reason     string
}

func main() {
	filePath := flag.String("f", "", "file to read words from (default: stdin)")
	minScore := flag.Int("min-score", 0, "only print words with at least this score")
	flag.Parse()

	var words []string
	if *filePath != "" {
		f, err := os.Open(*filePath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error opening file:", err)
			os.Exit(1)
		}
		defer f.Close()
		words = readWords(f)
	} else {
		words = readWords(os.Stdin)
	}

	for _, word := range words {
		result := ScoreWord(word)
		if result.Score < *minScore {
			continue
		}
		fmt.Printf(
			"%-20s score=%d  %-10s / %-10s  %d/%d  %s\n",
			result.Word,
			result.Score,
			result.Left,
			result.Right,
			result.LeftValue,
			result.RightValue,
			result.Reason,
		)
	}
}

func readWords(r io.Reader) []string {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)

	var words []string
	for scanner.Scan() {
		word := cleanWord(scanner.Text())
		if word != "" {
			words = append(words, word)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "error reading input:", err)
		os.Exit(1)
	}

	return words
}

func cleanWord(s string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) && r >= 'a' && r <= 'z' {
			b.WriteRune(r)
		}
	}

	return b.String()
}

func ScoreWord(word string) Result {
	values := letterValues(word)
	total := sum(values)

	result := Result{
		Word:   word,
		Score:  0,
		Reason: "no exact split",
	}

	if len(word) < 2 || total%2 != 0 {
		return result
	}

	target := total / 2

	// Tier 3: middle split, equal values, word already in final form.
	if len(word)%2 == 0 {
		mid := len(word) / 2
		left := word[:mid]
		right := word[mid:]

		leftValue := wordValue(left)
		rightValue := wordValue(right)

		if leftValue == rightValue && isSortedDesc(left) && isSortedAsc(right) {
			result.Left = left
			result.Right = right
			result.LeftValue = leftValue
			result.RightValue = rightValue
			result.Score = 3
			result.Reason = "no rearrangement needed"
			return result
		}
	}

	// Tier 1/2: exact split exists after rearranging.
	bestMask, found := findSubset(values, target, -1)
	if !found {
		return result
	}

	left, right := splitByMask(word, bestMask)
	leftValue := wordValue(left)
	rightValue := wordValue(right)

	result.Left = sortByValueDesc(left)
	result.Right = sortByValueAsc(right)
	result.LeftValue = leftValue
	result.RightValue = rightValue
	result.Score = 1
	result.Reason = "exact split exists"

	// Tier 2: exact split with equal number of letters.
	if len(word)%2 == 0 {
		equalSizeMask, equalSizeFound := findSubset(values, target, len(word)/2)
		if equalSizeFound {
			left, right := splitByMask(word, equalSizeMask)

			result.Left = sortByValueDesc(left)
			result.Right = sortByValueAsc(right)
			result.LeftValue = wordValue(left)
			result.RightValue = wordValue(right)
			result.Score = 2
			result.Reason = "exact split with equal letters"
		}
	}

	return result
}

func letterValues(word string) []int {
	values := make([]int, len(word))

	for i, r := range word {
		values[i] = int(r-'a') + 1
	}

	return values
}

func wordValue(word string) int {
	total := 0

	for _, r := range word {
		total += int(r-'a') + 1
	}

	return total
}

func sum(values []int) int {
	total := 0

	for _, value := range values {
		total += value
	}

	return total
}

func findSubset(values []int, target int, requiredSize int) (int, bool) {
	n := len(values)
	limit := 1 << n

	for mask := 1; mask < limit-1; mask++ {
		total := 0
		count := 0

		for i, value := range values {
			if mask&(1<<i) != 0 {
				total += value
				count++
			}
		}

		if total == target && (requiredSize == -1 || count == requiredSize) {
			return mask, true
		}
	}

	return 0, false
}

func splitByMask(word string, mask int) (string, string) {
	var left strings.Builder
	var right strings.Builder

	for i, r := range word {
		if mask&(1<<i) != 0 {
			left.WriteRune(r)
		} else {
			right.WriteRune(r)
		}
	}

	return left.String(), right.String()
}

func sortByValueDesc(word string) string {
	letters := strings.Split(word, "")

	sort.Slice(letters, func(i, j int) bool {
		return letters[i] > letters[j]
	})

	return strings.Join(letters, "")
}

func sortByValueAsc(word string) string {
	letters := strings.Split(word, "")

	sort.Slice(letters, func(i, j int) bool {
		return letters[i] < letters[j]
	})

	return strings.Join(letters, "")
}

func isSortedDesc(word string) bool {
	for i := 1; i < len(word); i++ {
		if word[i] > word[i-1] {
			return false
		}
	}
	return true
}

func isSortedAsc(word string) bool {
	for i := 1; i < len(word); i++ {
		if word[i] < word[i-1] {
			return false
		}
	}
	return true
}
