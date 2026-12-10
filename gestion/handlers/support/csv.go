package support

import (
	"encoding/csv"
	"io"
	"strings"
	"unicode"
)

// CSV writes a spreadsheet export separated by semicolons, as French spreadsheets expect, with any
// cell a spreadsheet would run as a formula turned into plain text: a name typed in the public
// trial form must not run on the accountant's computer.
type CSV struct {
	*csv.Writer
}

func NewCSV(w io.Writer) CSV {
	out := csv.NewWriter(w)
	out.Comma = ';'
	return CSV{out}
}

func (c CSV) Write(record []string) error {
	safe := make([]string, len(record))
	for i, cell := range record {
		safe[i] = plainCell(cell)
	}
	return c.Writer.Write(safe)
}

func (c CSV) WriteAll(records [][]string) error {
	for _, record := range records {
		if err := c.Write(record); err != nil {
			return err
		}
	}
	c.Flush()
	return c.Error()
}

// plainCell prefixes with an apostrophe a cell that starts like a formula; negative amounts stay
// numbers...
func plainCell(cell string) string {
	if cell == "" {
		return cell
	}
	switch cell[0] {
	case '=', '+', '@', '\t', '\r':
		return "'" + cell
	case '-':
		rest := strings.TrimPrefix(cell, "-")
		if rest == "" || !unicode.IsDigit(rune(rest[0])) {
			return "'" + cell
		}
	}
	return cell
}
