package fields

import (
	"bufio"
	"iter"
)

// Lines selects a window of input before column selection. A nil Limit or
// Tail imposes no bound. The zero value selects every line.
type Lines struct {
	Skip     int
	Limit    *int
	SkipLast int
	Tail     *int
}

func (l Lines) selectLines(scanner *bufio.Scanner) iter.Seq[string] {
	return func(yield func(string) bool) {
		if (l.Limit != nil && *l.Limit == 0) || (l.Tail != nil && *l.Tail == 0) {
			return
		}
		for range l.Skip {
			if !scanner.Scan() {
				return
			}
		}

		// Keep only the lines needed at the end. Grow the ring as input
		// arrives so a large count on a short stream stays cheap.
		var ring []string
		oldest := 0
		for i := 0; (l.Limit == nil || i < *l.Limit) && scanner.Scan(); i++ {
			line := next(scanner)
			if len(ring) < l.SkipLast || (l.Tail != nil && len(ring)-l.SkipLast < *l.Tail) {
				ring = append(ring, line)
				continue
			}
			if len(ring) > 0 {
				line, ring[oldest] = ring[oldest], line
				oldest = (oldest + 1) % len(ring)
			}
			if l.Tail == nil && !yield(line) {
				return
			}
		}

		if l.Tail != nil && scanner.Err() == nil {
			for i := range len(ring) - l.SkipLast {
				if !yield(ring[(oldest+i)%len(ring)]) {
					return
				}
			}
		}
	}
}
