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

// StringTable is a string storage object. It consists of a single
// string that is itself a collection of null-separated strings, as
// well as a lookup table that stores indexes to the start of each stored
// string.
// The purpose is to be able to reference a string by a simple
// incremental index, regardless of the underlying structure of the string data
type StringTable struct {
	data        string
	lookupTable []int32
}

// FindString finds a string by StringID. StringID comes from StringData, and
// is a lookup to StringTable null escaped strings
func (table *StringTable) FindString(stringID int) (string, error) {
	// Ensure that we can't go out of bounds
	if stringID >= len(table.lookupTable) || stringID < 0 {
		return "", ErrStringIDOutOfBounds
	}
	return table.stringAt(stringID)
}

// stringAt returns the string referenced by a lookup table entry, or an
// error if the entry points outside of the string data
func (table *StringTable) stringAt(stringID int) (string, error) {
	offset := int(table.lookupTable[stringID])
	if offset < 0 || offset >= len(table.data) {
		return "", ErrCorruptedStringTableData
	}
	s, _, _ := strings.Cut(table.data[offset:], stringTableNullTerminator)
	return s, nil
}

// AddString adds a new string to the table and returns
// its lookup index
func (table *StringTable) AddString(s string) int {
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
func (table *StringTable) AddOrFindString(s string) int {
	for i, existing := range table.All() {
		if strings.EqualFold(s, existing) {
			return i
		}
	}

	return table.AddString(s)
}

// Len returns the number of strings in the table
func (table *StringTable) Len() int {
	return len(table.lookupTable)
}

// All returns an iterator over each stringID and its string. Entries that
// reference out of bounds string data are skipped
func (table *StringTable) All() iter.Seq2[int, string] {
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
func (table *StringTable) Data() string {
	return table.data
}

// LookupTable returns a copy of the indexes to the start of each string in
// Data, as stored in a TexDataStringTable lump
func (table *StringTable) LookupTable() []int32 {
	return slices.Clone(table.lookupTable)
}

// NewFromExistingStringTableData creates a stringtable from existing stringtable data.
// stringdata is a single null-terminator separated string.
// lookupTable is a slice of indexes to the start of each string in the stringdata
// string.
func NewFromExistingStringTableData(stringdata string, lookupTable []int32) *StringTable {
	return &StringTable{
		data: stringdata,
		// Copy so that adding strings never writes to the caller's slice
		lookupTable: slices.Clone(lookupTable),
	}
}

// New creates a new Stringtable
func New() *StringTable {
	return &StringTable{
		data:        "",
		lookupTable: make([]int32, 0),
	}
}
