package fields

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Components returns a Spanner which is a superset of one or more other Spanner
// which can used to describe the columns to be selected.
//
// Example: "1,-3:-4,5:"
func Components(s string) ([]Columns, error) {
	splitComma := strings.Split(s, ",")

	var cols []Columns

	for _, single := range splitComma {
		spanner, err := Single(single)
		if err != nil {
			return nil, err
		}

		col, err := spanner.Spans(single)
		if err != nil {
			return nil, err
		}

		cols = append(cols, col)
	}

	return cols, nil
}

type comboColumns struct {
	cols []Columns
}

func Combine(cols []Columns) Columns {
	return &comboColumns{cols: cols}
}

func (cc *comboColumns) Columns(i int) []int {
	var indexes []int
	for _, c := range cc.cols {
		selections := c.Columns(i)
		indexes = append(indexes, selections...)
	}
	return indexes
}

// Single returns a Spanner which is capable of interpreting s as one item
// that can be parsed as one or more columns.
//
// Examples: "1", "-3:-4", "5:"
func Single(s string) (Spanner, error) {
	switch {
	case individualRe.MatchString(s):
		return &individualParser{}, nil
	case rangeRe.MatchString(s):
		return &rangeParser{}, nil
	case leftExpRe.MatchString(s):
		return &leftExpParser{}, nil
	case rightExpRe.MatchString(s):
		return &rightExpParser{}, nil
	default:
		return nil, fmt.Errorf("not valid syntax %q", s)
	}
}

// Columns is used to actually select on columns of an input.
type Columns interface {
	// Columns returns the set of selected columns given a length of input.
	Columns(int) []int
}

type individualColumn struct {
	column int
}

func (sc *individualColumn) Columns(n int) []int {
	return []int{resolve(sc.column, n) - 1}
}

// resolve converts a position counted from the right to a one-based column.
func resolve(column, n int) int {
	if column < 0 {
		return n + column + 1
	}
	return column
}

type rangeOfColumns struct {
	left, right int
}

func (roc *rangeOfColumns) Columns(n int) []int {
	return expand(roc.left, roc.right, n)
}

type leftExpColumns struct {
	leftIndex int
}

func (lec *leftExpColumns) Columns(n int) []int {
	return expand(1, lec.leftIndex, n)
}

type rightExpColumns struct {
	rightIndex int
}

func (rec *rightExpColumns) Columns(n int) []int {
	return expand(rec.rightIndex, -1, n)
}

func expand(left, right, n int) []int {
	left = resolve(left, n)
	right = resolve(right, n)
	if left < 1 || left > n || right < 1 || right > n {
		// Let validate report the offending endpoint without expanding the range.
		return []int{left - 1, right - 1}
	}
	return fill(left, right)
}

var (
	individualRe = regexp.MustCompile(`^(?P<n>-?[\d]+)$`)
	rangeRe      = regexp.MustCompile(`^(?P<l>-?[\d]+):(?P<r>-?[\d]+)$`)
	leftExpRe    = regexp.MustCompile(`^:(?P<n>-?[\d]+)$`)
	rightExpRe   = regexp.MustCompile(`^(?P<n>-?[\d]+):$`)
)

// Spanner needs to parse things in the formats:
// 1, -1 (single) (- means count back from right)
// 1:5 (range)
// 1: (right-expansion) (i.e. from this column to the right)
// :5 (left-expansion) (i.e. from this column to the left)
// and any combination of thereof.
type Spanner interface {
	Spans(string) (Columns, error)
}

type individualParser struct{}

func (ip *individualParser) Spans(s string) (Columns, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return nil, err
	}

	return &individualColumn{column: i}, nil
}

type rangeParser struct{}

func (rp *rangeParser) Spans(s string) (Columns, error) {
	numbers := strings.SplitN(s, ":", 2)
	if len(numbers) != 2 {
		return nil, fmt.Errorf("not a valid range %q", s)
	}

	left := numbers[0]
	right := numbers[1]

	leftN, err := parseNumber(left)
	if err != nil {
		return nil, err
	}

	rightN, err := parseNumber(right)
	if err != nil {
		return nil, err
	}

	return &rangeOfColumns{left: leftN, right: rightN}, nil
}

func parseNumber(value string) (int, error) {
	i, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("not a number: %q", value)
	}
	return i, nil
}

func fill(left, right int) []int {
	if left <= right {
		length := (right - left) + 1
		nums := make([]int, length)
		for i := 0; i < length; i++ {
			nums[i] = left + i - 1
		}
		return nums
	}

	length := (left - right) + 1
	nums := make([]int, length)
	for i := length - 1; i >= 0; i-- {
		nums[i] = left - i - 1
	}
	return nums
}

type leftExpParser struct{}

func (lep *leftExpParser) Spans(s string) (Columns, error) {
	n, err := parseNumber(s[1:]) // e.g. ":3", ":-3"
	if err != nil {
		return nil, err
	}

	return &leftExpColumns{leftIndex: n}, nil
}

type rightExpParser struct{}

func (rep *rightExpParser) Spans(s string) (Columns, error) {
	num := s[0 : len(s)-1] // e.g. "3:", "-3:"
	n, err := parseNumber(num)
	if err != nil {
		return nil, err
	}

	return &rightExpColumns{rightIndex: n}, nil
}
