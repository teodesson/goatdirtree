package main

import (
	"strings"
	"testing"
)

func TestParseAndRenderListing(t *testing.T) {
	input := ` Volume in drive C is Data
 Directory of C:\Archive

01/01/2020  10:00 AM    <DIR>          zeta
01/01/2020  10:00 AM               200 beta.txt
01/01/2020  10:00 AM    <DIR>          Alpha
               1 File(s)            200 bytes

 Directory of C:\Archive\zeta

01/01/2020  10:00 AM    <DIR>          .
01/01/2020  10:00 AM    <DIR>          ..
01/01/2020  10:00 AM                10 nested.txt
               1 File(s)             10 bytes
`

	root, err := parseListing(strings.NewReader(input))
	if err != nil {
		t.Fatalf("parseListing() error = %v", err)
	}

	const want = `Archive/
├── Alpha/
├── zeta/
│   └── nested.txt
└── beta.txt
`
	if got := renderTree(root); got != want {
		t.Fatalf("renderTree() =\n%s\nwant:\n%s", got, want)
	}
}

func TestParseListingRejectsDirectoryOutsideRoot(t *testing.T) {
	input := ` Directory of C:\Archive
 Directory of D:\Other
`
	if _, err := parseListing(strings.NewReader(input)); err == nil {
		t.Fatal("parseListing() error = nil, want directory outside root error")
	}
}

func TestRenderDriveRoot(t *testing.T) {
	root, err := parseListing(strings.NewReader(" Directory of E:\\\n"))
	if err != nil {
		t.Fatalf("parseListing() error = %v", err)
	}
	if got, want := renderTree(root), "E:/\n"; got != want {
		t.Fatalf("renderTree() = %q, want %q", got, want)
	}
}
