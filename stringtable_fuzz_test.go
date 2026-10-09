//go:build go1.18

package stringtable

import (
	"strings"
	"testing"
)

func FuzzStringTable(f *testing.F) {
	f.Add(texDataString, int32(0), int32(4), "foo")
	f.Add(texDataString+"\x00", int32(12), int32(-1), "")
	f.Fuzz(func(t *testing.T, data string, offset1, offset2 int32, s string) {
		if strings.Contains(s, stringTableNullTerminator) {
			t.Skip()
		}
		table := NewFromExistingStringTableData(data, []int32{offset1, offset2})
		_, _ = table.FindString(0)
		_, _ = table.FindString(1)
		id := table.AddOrFindString(s)
		if r, err := table.FindString(id); err != nil || !strings.EqualFold(r, s) {
			t.Errorf("Failed to get string. Expected: %q, actual: %q, err: %v", s, r, err)
		}
	})
}
