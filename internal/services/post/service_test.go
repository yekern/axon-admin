package post

import "testing"

func TestNormalizeSaveInput(t *testing.T) {
	got, aerr := normalizeSaveInput(SaveInput{Code: " dev ", Name: " 开发 ", Remark: "  ", Sort: 1})
	if aerr != nil {
		t.Fatalf("valid rejected: %+v", aerr)
	}
	if got.Code != "dev" || got.Name != "开发" || got.Status != "Y" {
		t.Fatalf("unexpected normalize result: %+v", got)
	}
	cases := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"missing code", SaveInput{Name: "n"}, "请输入岗位编码"},
		{"missing name", SaveInput{Code: "c"}, "请输入岗位名称"},
		{"sort range", SaveInput{Code: "c", Name: "n", Sort: 10000}, "排序值范围为 0-9999"},
		{"bad status", SaveInput{Code: "c", Name: "n", Status: "X"}, "岗位状态取值无效"},
	}
	for _, tc := range cases {
		_, err := normalizeSaveInput(tc.in)
		if err == nil || err.Message != tc.want {
			t.Fatalf("%s: err=%+v want %q", tc.name, err, tc.want)
		}
	}
}
