package stringtable

import (
	"errors"
	"reflect"
	"testing"
)

var texDataString = "foo\x00bar\x00baz\x00bat"
var texDataData = []int32{
	0,
	4,
	8,
	12,
}

func TestNewTable(t *testing.T) {
	expected := StringTable{}
	actual := *NewFromExistingStringTableData(texDataString, texDataData)
	if reflect.TypeOf(actual) != reflect.TypeOf(expected) {
		t.Errorf("Unexpected type. Expected: %s, actual: %s", reflect.TypeOf(expected), reflect.TypeOf(actual))
	}
}

func TestNewFromExistingStringTableData_CopiesLookupTable(t *testing.T) {
	lookupTable := make([]int32, 1, 2)
	table := NewFromExistingStringTableData("foo\x00", lookupTable)
	table.AddString("bar")
	if r := lookupTable[:2][1]; r != 0 {
		t.Errorf("Caller's lookup table was modified. Expected: 0, actual: %d", r)
	}
}

func TestStringTable_AddOrFindString(t *testing.T) {
	table := NewFromExistingStringTableData(texDataString, texDataData)
	if r := table.AddOrFindString("baz"); r != 2 {
		t.Errorf("Failed to find string. Expected: 2, actual: %d", r)
	}

	if r := table.AddOrFindString("newstring"); r != 4 {
		t.Errorf("Failed to add new string. Expected: 4, actual: %d", r)
	}

	if r := table.AddOrFindString("NewString"); r != 4 {
		t.Errorf("Failed to find added string. Expected: 4, actual: %d", r)
	}
}

func TestStringTable_AddOrFindString_Empty(t *testing.T) {
	table := NewFromExistingStringTableData("\x00foo\x00", []int32{0, 1})
	if r := table.AddOrFindString(""); r != 0 {
		t.Errorf("Failed to find empty string. Expected: 0, actual: %d", r)
	}

	table = New()
	table.AddString("foo")
	if r := table.AddOrFindString(""); r != 1 {
		t.Errorf("Failed to add empty string. Expected: 1, actual: %d", r)
	}
}

func TestStringTable_AddString(t *testing.T) {
	tables := map[string]*StringTable{
		"new":                  New(),
		"unterminated data":    NewFromExistingStringTableData(texDataString, texDataData),
		"null terminated data": NewFromExistingStringTableData(texDataString+"\x00", texDataData),
	}
	for name, table := range tables {
		t.Run(name, func(t *testing.T) {
			before, beforeErr := table.FindString(0)
			ids := map[string]int{}
			for _, s := range []string{"foo", "", "bar"} {
				ids[s] = table.AddString(s)
			}
			for s, id := range ids {
				if r, err := table.FindString(id); err != nil || r != s {
					t.Errorf("Failed to get added string. Expected: %q, actual: %q, err: %v", s, r, err)
				}
			}
			if after, _ := table.FindString(0); beforeErr == nil && after != before {
				t.Errorf("Existing string changed. Expected: %q, actual: %q", before, after)
			}
		})
	}
}

func TestStringTable_FindString(t *testing.T) {
	table := NewFromExistingStringTableData(texDataString, texDataData)
	if r, _ := table.FindString(0); r != "foo" {
		t.Errorf("Failed to get string. Expected: foo, actual: %s", r)
	}

	if r, _ := table.FindString(3); r != "bat" {
		t.Errorf("Failed to get string. Expected: bat, actual: %s", r)
	}

	for _, id := range []int{999, -1} {
		if r, err := table.FindString(id); r != "" || !errors.Is(err, ErrorStringIdOutOfBounds) {
			t.Errorf("Expected out of bounds error for id %d. Actual: %q, err: %v", id, r, err)
		}
	}
}

func TestStringTable_CorruptedLookupTable(t *testing.T) {
	for _, offset := range []int32{-1, 4, 99} {
		table := NewFromExistingStringTableData("foo\x00", []int32{offset})
		if r, err := table.FindString(0); r != "" || !errors.Is(err, ErrorCorruptedStringTableData) {
			t.Errorf("Expected corrupted data error for offset %d. Actual: %q, err: %v", offset, r, err)
		}
		if r := table.AddOrFindString("foo"); r != 1 {
			t.Errorf("Failed to add string past corrupted entry. Expected: 1, actual: %d", r)
		}
	}
}

func TestStringTable_Len(t *testing.T) {
	if r := New().Len(); r != 0 {
		t.Errorf("Unexpected length. Expected: 0, actual: %d", r)
	}

	table := NewFromExistingStringTableData(texDataString, texDataData)
	if r := table.Len(); r != 4 {
		t.Errorf("Unexpected length. Expected: 4, actual: %d", r)
	}

	table.AddString("newstring")
	if r := table.Len(); r != 5 {
		t.Errorf("Unexpected length. Expected: 5, actual: %d", r)
	}
}

func TestStringTable_All(t *testing.T) {
	table := NewFromExistingStringTableData(texDataString, []int32{0, 99, 8})
	var ids []int
	var strs []string
	for id, s := range table.All() {
		ids = append(ids, id)
		strs = append(strs, s)
	}
	if !reflect.DeepEqual(ids, []int{0, 2}) || !reflect.DeepEqual(strs, []string{"foo", "baz"}) {
		t.Errorf("Unexpected iteration. Expected: [0 2] [foo baz], actual: %v %v", ids, strs)
	}

	for id := range table.All() {
		if id != 0 {
			t.Errorf("Iteration continued after break. Expected: 0, actual: %d", id)
		}
		break
	}
}

func TestStringTable_DataAndLookupTable(t *testing.T) {
	table := NewFromExistingStringTableData(texDataString, texDataData)
	table.AddString("newstring")

	rebuilt := NewFromExistingStringTableData(table.Data(), table.LookupTable())
	for id, s := range table.All() {
		if r, err := rebuilt.FindString(id); err != nil || r != s {
			t.Errorf("Failed to get rebuilt string. Expected: %q, actual: %q, err: %v", s, r, err)
		}
	}

	table.LookupTable()[0] = 99
	if r, _ := table.FindString(0); r != "foo" {
		t.Errorf("Lookup table was modified through returned slice. Expected: foo, actual: %q", r)
	}
}
