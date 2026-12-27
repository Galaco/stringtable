[![Go Reference](https://pkg.go.dev/badge/github.com/galaco/stringtable.svg)](https://pkg.go.dev/github.com/galaco/stringtable)
[![Go report card](https://goreportcard.com/badge/github.com/galaco/stringtable)](https://goreportcard.com/report/github.com/galaco/stringtable)
[![CI](https://github.com/galaco/stringtable/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/galaco/stringtable/actions/workflows/ci.yml)

# Stringtable

> Stringtable is an indexed lookuptable containing 0 or more strings.


### Usage

Stringtable is a simple package. You can either:

* Create a new table
* Create a table from existing stringtable data (e.g. TexDataString* BSP lumps)

Here is a simple example:

```go

package main

import "github.com/galaco/stringtable"

func main() {
    table := stringtable.New()
    val := "foo"
    index := table.AddString(val)

    s,err := table.FindString(index)
    if err != nil {
        panic(err)
    }
    if s != val {
        panic("returned string doesnt match stored")
    }
}
```

Tables can also be loaded from, and written back to, BSP lump data:

```go
table := stringtable.FromData(texDataStringData, texDataStringTable)

// Matching is case-insensitive, as in VBSP
id := table.AddOrFindString("tools/toolsnodraw")

for id, s := range table.All() {
    fmt.Println(id, s)
}

texDataStringData, texDataStringTable = table.Data(), table.LookupTable()
```
