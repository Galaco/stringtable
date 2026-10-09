// Package stringtable implements the indexed string tables used by Valve's
// Source engine, such as the TexDataStringData and TexDataStringTable BSP
// lumps. A table is not safe for concurrent use.
package stringtable

import (
	"errors"
	"iter"
	"slices"
	"strings"
)

const (
	// stringTableNullTerminator string table entries are always null terminated
	stringTableNullTerminator = "\x00"
)

var (
	// ErrStringIDOutOfBounds occurs when a provided lookup index does not exist
	ErrStringIDOutOfBounds = errors.New("string id is out of stringtable bounds")
	// ErrCorruptedStringTableData occurs when the underlying string data mismatches with the lookup table
	ErrCorruptedStringTableData = errors.New("lookup table includes out of bounds references")
)

var (
	// Deprecated: Use ErrStringIDOutOfBounds.
	ErrorStringIdOutOfBounds = ErrStringIDOutOfBounds //lint:ignore ST1003 kept for compatibility
	// Deprecated: Use ErrCorruptedStringTableData.
	ErrorCorruptedStringTableData = ErrCorruptedStringTableData
)

// Table is a string storage object. It consists of a single
// string that is itself a collection of null-separated strings, as
// well as a lookup table that stores indexes to the start of each stored
// string.
// The purpose is to be able to reference a string by a simple
// incremental index, regardless of the underlying structure of the string data
type Table struct {
	data        string
	lookupTable []int32
}

// StringTable is the previous name for Table.
//
// Deprecated: Use Table.
type StringTable = Table

// FindString finds a string by its stringID, the index of its entry in
// the lookup table
func (table *Table) FindString(stringID int) (string, error) {
	// Ensure that we can't go out of bounds
	if stringID >= len(table.lookupTable) || stringID < 0 {
		return "", ErrStringIDOutOfBounds
	}
	return table.stringAt(stringID)
}

// stringAt returns the string referenced by a lookup table entry, or an
// error if the entry points outside of the string data
func (table *Table) stringAt(stringID int) (string, error) {
	offset := int(table.lookupTable[stringID])
	if offset < 0 || offset >= len(table.data) {
		return "", ErrCorruptedStringTableData
	}
	s, _, _ := strings.Cut(table.data[offset:], stringTableNullTerminator)
	return s, nil
}

// AddString adds a new string to the table and returns
// its lookup index
func (table *Table) AddString(s string) int {
	// Existing data may not terminate its final string
	if len(table.data) > 0 && !strings.HasSuffix(table.data, stringTableNullTerminator) {
		table.data += stringTableNullTerminator
	}
	outOffset := len(table.data)
	table.data += s + stringTableNullTerminator
	table.lookupTable = append(table.lookupTable, int32(outOffset))

	return len(table.lookupTable) - 1
}

// AddOrFindString adds a new string to the Table, unless it exists
// Returns the stringID of the newly added string, or the existing one if found.
// Matching is case-insensitive, so the existing string may differ in case from s
func (table *Table) AddOrFindString(s string) int {
	for i, existing := range table.All() {
		if strings.EqualFold(s, existing) {
			return i
		}
	}

	return table.AddString(s)
}

// Len returns the number of strings in the table
func (table *Table) Len() int {
	return len(table.lookupTable)
}

// All returns an iterator over each stringID and its string. Entries that
// reference out of bounds string data are skipped
func (table *Table) All() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i := range table.lookupTable {
			s, err := table.stringAt(i)
			if err != nil {
				continue
			}
			if !yield(i, s) {
				return
			}
		}
	}
}

// Data returns the null-terminator separated string data, as stored in a
// TexDataStringData lump
func (table *Table) Data() string {
	return table.data
}

// LookupTable returns a copy of the indexes to the start of each string in
// Data, as stored in a TexDataStringTable lump
func (table *Table) LookupTable() []int32 {
	return slices.Clone(table.lookupTable)
}

// FromData creates a Table from existing stringtable data.
// data is a single null-terminator separated string.
// lookupTable is a slice of indexes to the start of each string in data.
func FromData(data string, lookupTable []int32) *Table {
	return &Table{
		data: data,
		// Copy so that adding strings never writes to the caller's slice
		lookupTable: slices.Clone(lookupTable),
	}
}

// NewFromExistingStringTableData creates a Table from existing stringtable data.
//
// Deprecated: Use FromData.
func NewFromExistingStringTableData(stringdata string, lookupTable []int32) *Table {
	return FromData(stringdata, lookupTable)
}

// New creates a new, empty Table
func New() *Table {
	return &Table{
		data:        "",
		lookupTable: make([]int32, 0),
	}
}
