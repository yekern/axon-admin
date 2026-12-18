package xlsx

import (
	"archive/zip"
	"bytes"
	"fmt"
	"testing"
)

func TestReadFirstSheetRejectsTooManyEntries(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i < maxXlsxEntries+1; i++ {
		if _, err := zw.Create(fmt.Sprintf("f%d.txt", i)); err != nil {
			t.Fatalf("create zip entry: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if _, err := ReadFirstSheet(buf.Bytes()); err == nil {
		t.Fatal("archive with too many entries should be rejected")
	}
}

func TestBuildAndReadFirstSheet(t *testing.T) {
	rows := [][]string{
		{"字典标签", "字典值", "备注"},
		{"男", "male", "a&b <c>"},
		{"女", "female", ""},
	}
	data, err := Build("dict", rows)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	got, err := ReadFirstSheet(data)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("rows=%d want 3: %#v", len(got), got)
	}
	if got[1][0] != "男" || got[1][1] != "male" || got[1][2] != "a&b <c>" {
		t.Fatalf("row1=%#v", got[1])
	}
}
