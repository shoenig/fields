package fields

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Apply writes the selected columns in the requested order. An empty cutset
// splits on whitespace. Otherwise each character in cutset separates fields.
func Apply(columns Columns, cutset string, input io.Reader, output io.Writer) error {
	// Need to know how many words there are so columns can know how many /
	// which words to select on to forward into the output.
	// There's a more efficient way to do this that involves reading words one
	// at a time and keeping track until we resolve the columns selection,
	// but meh.

	scanner := bufio.NewScanner(input)

	for scanner.Scan() {
		words := read(scanner.Text(), cutset)
		if len(words) == 0 {
			continue
		}
		if err := process(words, output, columns); err != nil {
			return err
		}
	}

	return scanner.Err()
}

func process(words []string, output io.Writer, columns Columns) error {
	// compute which columns are going to be selected
	cols := columns.Columns(len(words))

	// check the selected columns are possible
	if err := validate(cols, len(words)); err != nil {
		return err
	}

	// select the words of the wanted columns
	chosen := zip(cols, words)

	// write the selected columns to the output
	if err := write(chosen, output); err != nil {
		return err
	}

	// append a newline character after each line
	if _, err := io.WriteString(output, "\n"); err != nil {
		return err
	}

	return nil
}

func write(words []string, output io.Writer) error {
	o := strings.Join(words, " ")
	_, err := io.WriteString(output, o)
	return err
}

func validate(cols []int, n int) error {
	if len(cols) == 0 {
		return errors.New("no columns match input length")
	}

	maxCol := n - 1
	for _, col := range cols {
		if col > maxCol {
			return fmt.Errorf("column %d is out of range [0,%d]", col, maxCol)
		}
	}
	return nil
}

func zip(cols []int, words []string) []string {
	chosen := make([]string, 0, len(cols))
	for _, col := range cols {
		chosen = append(chosen, words[col])
	}
	return chosen
}

func read(line, cutset string) []string {
	if cutset == "" {
		return strings.Fields(line)
	}
	return strings.FieldsFunc(line, func(r rune) bool {
		return strings.ContainsRune(cutset, r)
	})
}
