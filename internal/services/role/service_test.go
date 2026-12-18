package role

import (
	"context"
	"testing"
)

func TestNormalizeRoleDefaultsAndValidation(t *testing.T) {
	s := &Service{}
	got, aerr := s.normalize(context.Background(), SaveInput{Name: " 运营 ", Key: " operator ", DeptIDs: []uint64{1}})
	if aerr != nil {
		t.Fatalf("valid rejected: %+v", aerr)
	}
	if got.Name != "运营" || got.Key != "operator" || got.Status != "Y" || got.DataScope != "all" || len(got.DeptIDs) != 0 {
		t.Fatalf("unexpected normalize: %+v", got)
	}
	cases := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"missing name", SaveInput{Key: "k"}, "请输入角色名称"},
		{"missing key", SaveInput{Name: "n"}, "请输入角色标识"},
		{"bad status", SaveInput{Name: "n", Key: "k", Status: "X"}, "角色状态取值无效"},
		{"bad scope", SaveInput{Name: "n", Key: "k", DataScope: "x"}, "数据范围取值无效"},
	}
	for _, tc := range cases {
		_, err := s.normalize(context.Background(), tc.in)
		if err == nil || err.Message != tc.want {
			t.Fatalf("%s: err=%+v want %q", tc.name, err, tc.want)
		}
	}
}
