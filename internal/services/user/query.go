package user

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/yekern/axon/database"
	axonhttp "github.com/yekern/axon/http"
	"github.com/yekern/axon/support"

	"axon-admin/internal/models"
	"axon-admin/internal/services/rbac"
	"axon-admin/internal/shared"
	"axon-admin/internal/shared/pagination"
)

var (
	adminEmailRe  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	adminMobileRe = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

// List 返回用户分页列表。
func (s *Service) List(ctx context.Context, identity *support.Identity, q ListQuery) (*database.ListResult[Item], *axonhttp.Error) {
	items, total, page, pageSize, aerr := s.queryItems(ctx, identity, q, true)
	if aerr != nil {
		return nil, aerr
	}
	return &database.ListResult[Item]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

// Export 导出满足筛选条件的用户列表为 xlsx 字节流。
func (s *Service) Export(ctx context.Context, identity *support.Identity, q ListQuery) ([]byte, string, *axonhttp.Error) {
	items, _, _, _, aerr := s.queryItems(ctx, identity, q, false)
	if aerr != nil {
		return nil, "", aerr
	}
	data, err := buildUsersXLSX(items)
	if err != nil {
		return nil, "", shared.Internal(err)
	}
	return data, "用户列表.xlsx", nil
}

func (s *Service) queryItems(ctx context.Context, identity *support.Identity, q ListQuery, paginate bool) ([]Item, int64, int, int, *axonhttp.Error) {
	if _, aerr := s.access(ctx, identity); aerr != nil {
		return nil, 0, 0, 0, aerr
	}
	page, pageSize := pagination.Normalize(q.Query)
	deptIDs, aerr := s.resolveDeptFilter(ctx, q)
	if aerr != nil {
		return nil, 0, 0, 0, aerr
	}
	var total int64
	countDB := applyUserFilters(s.users.DB().WithContext(ctx).Model(&models.AdminUser{}), q, deptIDs)
	if err := countDB.Count(&total).Error; err != nil {
		return nil, 0, 0, 0, shared.Internal(err)
	}
	findDB := applyUserFilters(s.users.DB().WithContext(ctx).Model(&models.AdminUser{}), q, deptIDs)
	if paginate {
		findDB = findDB.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize)
	} else {
		findDB = findDB.Order("id ASC")
	}
	var users []models.AdminUser
	if err := findDB.Find(&users).Error; err != nil {
		return nil, 0, 0, 0, shared.Internal(err)
	}
	items, err := s.enrich(ctx, users)
	if err != nil {
		return nil, 0, 0, 0, shared.Internal(err)
	}
	return items, total, page, pageSize, nil
}

func applyUserFilters(db *gorm.DB, q ListQuery, deptIDs []uint64) *gorm.DB {
	if kw := strings.TrimSpace(q.Keyword); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("(username LIKE ? OR nickname LIKE ?)", like, like)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	if q.NoDept {
		db = db.Where("NOT EXISTS (SELECT 1 FROM admin_user_dept AS ud WHERE ud.user_id = admin_user.id)")
	} else if len(deptIDs) > 0 {
		db = db.Where("EXISTS (SELECT 1 FROM admin_user_dept AS ud WHERE ud.user_id = admin_user.id AND ud.dept_id IN ?)", deptIDs)
	}
	return db
}

func (s *Service) resolveDeptFilter(ctx context.Context, q ListQuery) ([]uint64, *axonhttp.Error) {
	if q.NoDept || q.DeptID == 0 {
		return nil, nil
	}
	ids := []uint64{q.DeptID}
	if !q.IncludeChildren {
		return ids, nil
	}
	type pair struct {
		Id       uint64
		ParentId uint64
	}
	var pairs []pair
	if err := s.users.DB().WithContext(ctx).Table("admin_dept").Select("id, parent_id").Where("deleted_at IS NULL").Scan(&pairs).Error; err != nil {
		return nil, shared.Internal(err)
	}
	children := make(map[uint64][]uint64)
	for _, p := range pairs {
		children[p.ParentId] = append(children[p.ParentId], p.Id)
	}
	seen := map[uint64]bool{q.DeptID: true}
	queue := append([]uint64(nil), children[q.DeptID]...)
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if seen[cur] {
			continue
		}
		seen[cur] = true
		ids = append(ids, cur)
		queue = append(queue, children[cur]...)
	}
	return ids, nil
}

func (s *Service) enrich(ctx context.Context, users []models.AdminUser) ([]Item, error) {
	items := make([]Item, len(users))
	if len(users) == 0 {
		return items, nil
	}
	ids := make([]uint64, 0, len(users))
	index := make(map[uint64]int, len(users))
	for i := range users {
		u := &users[i]
		ids = append(ids, u.ID)
		index[u.ID] = i
		items[i] = Item{
			ID:        strconv.FormatUint(u.ID, 10),
			Username:  u.Username,
			Nickname:  u.Nickname,
			Avatar:    u.Avatar,
			Email:     u.Email,
			Mobile:    u.Mobile,
			Status:    u.Status,
			ExpiresAt: u.ExpiresAt,
			Online:    rbac.IsOnline(ctx, s.app.Cache(), strconv.FormatUint(u.ID, 10)),
			Roles:     []string{},
			RolesID:   []string{},
			DeptID:    "0",
			DeptIDs:   []string{},
			DeptNames: []string{},
			PostIDs:   []string{},
			PostNames: []string{},
			CreatedAt: u.CreatedAt.Unix(),
			LastLogin: u.LastLoginAt,
		}
	}
	db := s.users.DB().WithContext(ctx)
	type roleRow struct {
		UserId   uint64
		RoleId   uint64
		RoleName string
	}
	var roles []roleRow
	if err := db.Table("admin_user_role").
		Joins("JOIN admin_role ON admin_role.id = admin_user_role.role_id").
		Where("admin_user_role.user_id IN ? AND admin_role.deleted_at IS NULL", ids).
		Order("admin_role.id ASC").
		Select("admin_user_role.user_id AS user_id, admin_role.id AS role_id, admin_role.name AS role_name").
		Scan(&roles).Error; err != nil {
		return nil, err
	}
	for _, row := range roles {
		if idx, ok := index[row.UserId]; ok {
			items[idx].Roles = append(items[idx].Roles, row.RoleName)
			items[idx].RolesID = append(items[idx].RolesID, strconv.FormatUint(row.RoleId, 10))
		}
	}
	type deptRow struct {
		UserId   uint64
		DeptId   uint64
		DeptName string
	}
	var depts []deptRow
	if err := db.Table("admin_user_dept").
		Joins("JOIN admin_dept ON admin_dept.id = admin_user_dept.dept_id").
		Where("admin_user_dept.user_id IN ? AND admin_dept.deleted_at IS NULL", ids).
		Order("admin_user_dept.sort ASC, admin_dept.id ASC").
		Select("admin_user_dept.user_id AS user_id, admin_dept.id AS dept_id, admin_dept.name AS dept_name").
		Scan(&depts).Error; err != nil {
		return nil, err
	}
	for _, row := range depts {
		if idx, ok := index[row.UserId]; ok {
			deptID := strconv.FormatUint(row.DeptId, 10)
			if len(items[idx].DeptIDs) == 0 {
				items[idx].DeptID = deptID
			}
			items[idx].DeptIDs = append(items[idx].DeptIDs, deptID)
			items[idx].DeptNames = append(items[idx].DeptNames, row.DeptName)
		}
	}
	type postRow struct {
		UserId   uint64
		PostId   uint64
		PostName string
	}
	var posts []postRow
	if err := db.Table("admin_user_post").
		Joins("JOIN admin_post ON admin_post.id = admin_user_post.post_id").
		Where("admin_user_post.user_id IN ? AND admin_post.deleted_at IS NULL", ids).
		Order("admin_post.sort ASC, admin_post.id ASC").
		Select("admin_user_post.user_id AS user_id, admin_post.id AS post_id, admin_post.name AS post_name").
		Scan(&posts).Error; err != nil {
		return nil, err
	}
	for _, row := range posts {
		if idx, ok := index[row.UserId]; ok {
			items[idx].PostIDs = append(items[idx].PostIDs, strconv.FormatUint(row.PostId, 10))
			items[idx].PostNames = append(items[idx].PostNames, row.PostName)
		}
	}
	return items, nil
}

func normalizeInput(in SaveInput, isCreate bool) (SaveInput, *axonhttp.Error) {
	in.Username = strings.TrimSpace(in.Username)
	in.Nickname = strings.TrimSpace(in.Nickname)
	in.Email = strings.TrimSpace(in.Email)
	in.Mobile = strings.TrimSpace(in.Mobile)
	if in.Status == "" {
		in.Status = models.AdminStatusEnabled
	}
	switch {
	case in.Username == "":
		return in, shared.BadRequest("请输入用户名")
	case utf8.RuneCountInString(in.Username) > 64:
		return in, shared.BadRequest("用户名不能超过 64 个字符")
	case isCreate && in.Password == "":
		return in, shared.BadRequest("请输入密码")
	case utf8.RuneCountInString(in.Nickname) > 64:
		return in, shared.BadRequest("昵称不能超过 64 个字符")
	case in.Email != "" && !adminEmailRe.MatchString(in.Email):
		return in, shared.BadRequest("请输入正确的邮箱地址")
	case in.Mobile != "" && !adminMobileRe.MatchString(in.Mobile):
		return in, shared.BadRequest("请输入正确的手机号码")
	case in.Status != models.AdminStatusEnabled && in.Status != models.AdminStatusDisabled:
		return in, shared.BadRequest("用户状态取值无效")
	case in.ExpiresAt < 0:
		return in, shared.BadRequest("到期时间无效")
	}
	if isCreate {
		in.ID = 0
	}
	orderedDepts := make([]uint64, 0, len(in.DeptIDs)+1)
	seenDept := make(map[uint64]bool, len(in.DeptIDs)+1)
	addDept := func(id uint64) {
		if id == 0 || seenDept[id] {
			return
		}
		seenDept[id] = true
		orderedDepts = append(orderedDepts, id)
	}
	addDept(in.DeptID)
	for _, id := range in.DeptIDs {
		addDept(id)
	}
	in.DeptIDs = orderedDepts
	in.PostIDs = dedupeUint64(in.PostIDs)
	in.RoleIDs = dedupeUint64(in.RoleIDs)
	return in, nil
}

func parseUserID(raw string) (uint64, *axonhttp.Error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, shared.BadRequest("缺少用户 ID")
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, shared.BadRequest("无效的用户 ID")
	}
	return id, nil
}
