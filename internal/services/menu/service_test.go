package menu

import (
	"testing"

	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

func TestBuildRouteTreeFiltersAndLocalizes(t *testing.T) {
	rows := []models.AdminMenu{
		{Model: testModel(1), Pid: 0, Name: "System", Title: "系统管理", TitleI18n: `{"en":"System"}`, Type: models.AdminMenuTypeDir, Icon: "ep:setting", Path: "/system", Sort: 2, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
		{Model: testModel(2), Pid: 1, Name: "PermissionMenu", Title: "菜单管理", TitleI18n: `{"en":"Menu Management"}`, Type: models.AdminMenuTypeMenu, Icon: "ep:menu", Path: "/system/menu", Component: "permission/menu/index", Permission: "permission:menu:list", Sort: 1, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
		{Model: testModel(3), Pid: 1, Name: "HiddenMenu", Title: "隐藏菜单", Type: models.AdminMenuTypeMenu, Path: "/system/hidden", Component: "system/hidden/index", Sort: 2, IsVisible: models.AdminStatusDisabled, Status: models.AdminStatusEnabled},
		{Model: testModel(4), Pid: 0, Name: "EmptyDir", Title: "空目录", Type: models.AdminMenuTypeDir, Path: "/empty", Sort: 3, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
	}

	zh := buildRouteTree(rows, "zh")
	if len(zh) != 1 || zh[0].Name != "System" {
		t.Fatalf("zh roots = %+v, want only System (empty dir pruned)", zh)
	}
	if zh[0].Meta.Title != "系统管理" || zh[0].Meta.Rank != 2 || !zh[0].Meta.ShowLink {
		t.Fatalf("zh system meta = %+v", zh[0].Meta)
	}
	if zh[0].Meta.TitleI18n["zh"] != "系统管理" || zh[0].Meta.TitleI18n["en"] != "System" {
		t.Fatalf("system titleI18n = %+v", zh[0].Meta.TitleI18n)
	}
	if len(zh[0].Children) != 2 {
		t.Fatalf("zh children = %d, want 2", len(zh[0].Children))
	}
	child := zh[0].Children[0]
	if child.Component != "permission/menu/index" || child.Meta.Title != "菜单管理" || child.Meta.Rank != 1 {
		t.Fatalf("zh child = %+v", child)
	}
	if hidden := zh[0].Children[1]; hidden.Meta.ShowLink {
		t.Fatalf("hidden menu should have showLink=false: %+v", hidden.Meta)
	}

	en := buildRouteTree(rows, "en")
	if en[0].Meta.Title != "System" || en[0].Children[0].Meta.Title != "Menu Management" {
		t.Fatalf("en titles = %q / %q", en[0].Meta.Title, en[0].Children[0].Meta.Title)
	}
	if en[0].Meta.TitleI18n["zh"] != "系统管理" || en[0].Children[0].Meta.TitleI18n["zh"] != "菜单管理" {
		t.Fatalf("en titleI18n fallback zh = %+v / %+v", en[0].Meta.TitleI18n, en[0].Children[0].Meta.TitleI18n)
	}
}

func TestBuildMenuItemsSerializesIDsAndTitleI18n(t *testing.T) {
	rows := []models.AdminMenu{
		{Model: testModel(10), Pid: 0, Name: "System", Title: "系统管理", TitleI18n: `{"en":"System"}`, Type: models.AdminMenuTypeDir, Sort: 2, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
		{Model: testModel(20), Pid: 10, Name: "PermissionMenu", Title: "菜单管理", TitleI18n: `{"en":"Menu Management"}`, Type: models.AdminMenuTypeMenu, Path: "/system/menu", Component: "permission/menu/index", Sort: 1, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
		{Model: testModel(30), Pid: 20, Name: "PermissionMenuAdd", Title: "新增菜单", Type: models.AdminMenuTypeButton, Permission: "permission:menu:add", Sort: 1, IsVisible: models.AdminStatusEnabled, Status: models.AdminStatusEnabled},
	}

	roots := buildMenuItems(rows)
	if len(roots) != 1 || roots[0].ID != "10" || roots[0].Pid != "0" {
		t.Fatalf("roots = %+v", roots)
	}
	if len(roots[0].Children) != 1 || roots[0].Children[0].ID != "20" || roots[0].Children[0].Pid != "10" {
		t.Fatalf("children = %+v", roots[0].Children)
	}
	menu := roots[0].Children[0]
	if menu.TitleI18n["en"] != "Menu Management" {
		t.Fatalf("title_i18n = %+v", menu.TitleI18n)
	}
	if len(menu.Children) != 1 || menu.Children[0].Type != models.AdminMenuTypeButton || menu.Children[0].Permission != "permission:menu:add" {
		t.Fatalf("buttons = %+v", menu.Children)
	}
}

func TestNormalizeSaveInputRules(t *testing.T) {
	got, aerr := normalizeSaveInput(SaveInput{
		Name:      "  System  ",
		Title:     "  系统管理  ",
		Type:      models.AdminMenuTypeDir,
		Path:      "  /system  ",
		Sort:      2,
		TitleI18n: map[string]string{"en": " System ", "ko": "   "},
	})
	if aerr != nil {
		t.Fatalf("valid dir rejected: %+v", aerr)
	}
	if got.Name != "System" || got.Title != "系统管理" || got.Path != "/system" {
		t.Fatalf("trim mismatch: %+v", got)
	}
	if got.IsVisible != models.AdminStatusEnabled || got.Status != models.AdminStatusEnabled {
		t.Fatalf("defaults mismatch: %+v", got)
	}
	if len(got.TitleI18n) != 1 || got.TitleI18n["en"] != "System" {
		t.Fatalf("title_i18n cleanup mismatch: %+v", got.TitleI18n)
	}

	button, aerr := normalizeSaveInput(SaveInput{
		Name:       "PermissionMenuAdd",
		Title:      "新增菜单",
		Type:       models.AdminMenuTypeButton,
		Permission: "  permission:menu:add  ",
	})
	if aerr != nil {
		t.Fatalf("valid button rejected: %+v", aerr)
	}
	if button.Permission != "permission:menu:add" {
		t.Fatalf("permission trim mismatch: %q", button.Permission)
	}

	cases := []struct {
		name string
		in   SaveInput
		want string
	}{
		{"missing name", SaveInput{Title: "t", Type: 0, Path: "/x"}, "请输入菜单名称"},
		{"missing path", SaveInput{Name: "n", Title: "t", Type: 1}, "请输入路由路径"},
		{"missing permission", SaveInput{Name: "n", Title: "t", Type: 2}, "请输入权限标识"},
		{"bad type", SaveInput{Name: "n", Title: "t", Type: 9, Path: "/x"}, "无效的菜单类型"},
		{"bad sort", SaveInput{Name: "n", Title: "t", Type: 0, Path: "/x", Sort: 1000}, "排序值范围为 0-999"},
		{"bad visible", SaveInput{Name: "n", Title: "t", Type: 0, Path: "/x", IsVisible: "X"}, "是否可见取值无效"},
	}
	for _, tc := range cases {
		_, err := normalizeSaveInput(tc.in)
		if err == nil || err.Message != tc.want {
			t.Fatalf("%s: err=%+v want message %q", tc.name, err, tc.want)
		}
	}
}

// testModel builds a database.Model with a fixed ID without invoking the
// snowflake generator (tests only assert tree/serialization behavior).
func testModel(id uint64) database.Model {
	return database.Model{ID: id}
}
