package user

import "testing"

func TestNormalizeInput(t *testing.T) {
	got, aerr := normalizeInput(SaveInput{
		Username:  " alice ",
		Password:  "alice123",
		Nickname:  " Alice ",
		Email:     " alice@example.com ",
		Mobile:    " 13800138000 ",
		DeptID:    2,
		DeptIDs:   []uint64{1, 2, 3, 3},
		PostIDs:   []uint64{5, 5, 0},
		RoleIDs:   []uint64{8, 8},
		ExpiresAt: 0,
	}, true)
	if aerr != nil {
		t.Fatalf("valid rejected: %+v", aerr)
	}
	if got.Username != "alice" || got.Nickname != "Alice" || got.Email != "alice@example.com" || got.Status != "Y" {
		t.Fatalf("unexpected normalize: %+v", got)
	}
	wantDepts := []uint64{2, 1, 3}
	if len(got.DeptIDs) != len(wantDepts) {
		t.Fatalf("depts=%v want %v", got.DeptIDs, wantDepts)
	}
	for i := range wantDepts {
		if got.DeptIDs[i] != wantDepts[i] {
			t.Fatalf("depts=%v want %v", got.DeptIDs, wantDepts)
		}
	}
	if len(got.PostIDs) != 1 || got.PostIDs[0] != 5 || len(got.RoleIDs) != 1 || got.RoleIDs[0] != 8 {
		t.Fatalf("dedupe failed: posts=%v roles=%v", got.PostIDs, got.RoleIDs)
	}
	cases := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"create missing password", SaveInput{Username: "u"}, "请输入密码"},
		{"bad email", SaveInput{Username: "u", Password: "123456", Email: "bad"}, "请输入正确的邮箱地址"},
		{"bad mobile", SaveInput{Username: "u", Password: "123456", Mobile: "12345"}, "请输入正确的手机号码"},
		{"bad status", SaveInput{Username: "u", Password: "123456", Status: "X"}, "用户状态取值无效"},
	}
	for _, tc := range cases {
		_, err := normalizeInput(tc.in, true)
		if err == nil || err.Message != tc.want {
			t.Fatalf("%s: err=%+v want %q", tc.name, err, tc.want)
		}
	}
	// 编辑时密码可空
	if _, err := normalizeInput(SaveInput{Username: "u", Password: ""}, false); err != nil {
		t.Fatalf("update with empty password rejected: %+v", err)
	}
}
