package xlsx

import "testing"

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
