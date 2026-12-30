package catalog

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

func (b Book) Available() bool {
	return b.LoanDays == 0
}

func LoadCSV(r io.Reader) ([]Book, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: %w", err)
	}
	if len(header) != 3 || header[0] != "id" || header[1] != "title" || header[2] != "loan_days" {
		return nil, fmt.Errorf("line 1: header must be id,title,loan_days")
	}

	var books []Book
	seen := make(map[int]int)
	line := 1
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if len(record) != 3 {
			return nil, fmt.Errorf("line %d: expected 3 fields, got %d", line, len(record))
		}

		id, err := strconv.Atoi(strings.TrimSpace(record[0]))
		if err != nil || id < 0 {
			return nil, fmt.Errorf("line %d: invalid id %q", line, record[0])
		}

		title := strings.TrimSpace(record[1])
		if title == "" {
			return nil, fmt.Errorf("line %d: empty title", line)
		}

		loanDays, err := strconv.Atoi(strings.TrimSpace(record[2]))
		if err != nil || loanDays < 0 {
			return nil, fmt.Errorf("line %d: invalid loan_days %q", line, record[2])
		}

		if firstLine, ok := seen[id]; ok {
			return nil, fmt.Errorf("line %d: duplicate id %d (first seen on line %d)", line, id, firstLine)
		}
		seen[id] = line

		books = append(books, Book{ID: id, Title: title, LoanDays: loanDays})
	}
	return books, nil
}

func Sequential(books []Book) int {
	count := 0
	for _, b := range books {
		if b.Available() {
			count++
		}
	}
	return count
}
