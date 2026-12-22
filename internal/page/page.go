// Package page models the pages of a book in the library at the-library.ls8h.com.
package page

import (
	"bytes"
	"strings"
)

const (
	Cols = 80
	Rows = 40

	// MaxPages is the number of pages in one book.
	MaxPages = 410

	// CellAspect is the height of a character cell divided by its width,
	// measured on a screenshot of the site (24.141px / 9.022px).
	CellAspect = 24.141 / 9.022
)

// Page is a full page of text, indexed by row and then column.
type Page [Rows][Cols]byte

// Book is a run of pages, starting at the first page of a book. The first page
// is a right page on its own. Then the pages face each other in pairs:
// 1] [2 3] [4 5] and so on.
type Book []Page

// NewBook returns a book of n blank pages.
func NewBook(n int) Book {
	k := make(Book, n)
	for i := range k {
		for row := range k[i] {
			for col := range k[i][row] {
				k[i][row][col] = ' '
			}
		}
	}
	return k
}

// pin replaces a space at either end of a query. A search box may trim a
// query, and a lost leading space would shift every page.
const pin = '.'

// Query returns the book as one search query. The site wraps text every Cols
// characters and starts a new page every Rows lines, so nothing separates the
// rows or the pages.
//
// The site fills pages after the query with random text. With fill, blank
// pages are added up to the end of the book to prevent that.
func (k Book) Query(fill bool) string {
	n := len(k)
	if fill {
		n = MaxPages
	}
	q := bytes.Repeat([]byte{' '}, n*Rows*Cols)
	for i := range k {
		for row := range k[i] {
			copy(q[(i*Rows+row)*Cols:], k[i][row][:])
		}
	}
	for _, c := range []*byte{&q[0], &q[len(q)-1]} {
		if *c == ' ' {
			*c = pin
		}
	}
	return string(q)
}

// String returns the page with a line break after every row.
func (p *Page) String() string {
	var b strings.Builder
	b.Grow(Rows * (Cols + 1))
	for _, row := range p {
		b.Write(row[:])
		b.WriteByte('\n')
	}
	return b.String()
}
