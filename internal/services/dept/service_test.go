package dept

import (
	"testing"

	"github.com/yekern/axon/database"

	"axon-admin/internal/models"
)

func TestBuildTree(t *testing.T) {
	rows := []models.AdminDept{
		{Model: database.Model{ID: 1}, ParentId: 0, Name: "总部", LeaderId: 10, Sort: 1, Status: "Y"},
		{Model: database.Model{ID: 2}, ParentId: 1, Name: "研发部", LeaderId: 20, Sort: 2, Status: "Y"},
		{Model: database.Model{ID: 3}, ParentId: 1, Name: "运营部", LeaderId: 0, Sort: 1, Status: "Y"},
		{Model: database.Model{ID: 4}, ParentId: 99, Name: "孤儿部门", Sort: 3, Status: "Y"},
	}
	leaders := map[uint64]string{10: "超管", 20: "张三"}
	roots := buildTree(rows, leaders)
	if len(roots) != 2 {
		t.Fatalf("roots=%d want 2", len(roots))
	}
	if roots[0].ID != "1" || roots[0].LeaderName != "超管" {
		t.Fatalf("root[0]=%+v", roots[0])
	}
	if len(roots[0].Children) != 2 {
		t.Fatalf("children=%d want 2", len(roots[0].Children))
	}
	if roots[0].Children[0].ID != "2" || roots[0].Children[0].LeaderName != "张三" {
		t.Fatalf("child[0]=%+v", roots[0].Children[0])
	}
	if roots[0].Children[1].Children == nil {
		t.Fatal("leaf children must be non-nil slice for frontend tree")
	}
	if roots[1].ID != "4" {
		t.Fatalf("orphan root=%+v", roots[1])
	}
}
