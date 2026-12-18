package seeders

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yekern/axon"
	"github.com/yekern/axon/crypt"
	"github.com/yekern/axon/seed"

	appconfig "axon-admin/config"
	"axon-admin/internal/models"
)

// DemoSeeder creates idempotent sample data for the public demo environment.
// It runs only when config.demo.enabled is true (DEMO_ENABLED=true).
type DemoSeeder struct {
	app *axon.Application
}

// NewDemoSeeder constructs DemoSeeder.
func NewDemoSeeder(app *axon.Application) *DemoSeeder {
	return &DemoSeeder{app: app}
}

// Run implements seed.Seeder.
func (s *DemoSeeder) Run(ctx context.Context) error {
	if s.app == nil || s.app.DB() == nil {
		return errors.New("demo seeder: DB not injected")
	}
	cfg := appconfig.LoadDemo(s.app)
	if !cfg.Enabled {
		return nil
	}
	username := strings.TrimSpace(cfg.Username)
	password := cfg.Password
	db := s.app.DB().WithContext(ctx)

	// Allow `seed --only demo` on a fresh database: ensure base menus/admin exist.
	var menuCount int64
	if err := db.Model(&models.AdminMenu{}).Count(&menuCount).Error; err != nil {
		return err
	}
	if menuCount == 0 {
		if err := NewAdminSeeder(s.app).Run(ctx); err != nil {
			return err
		}
	}

	// Departments.
	tech, err := ensureDemoDept(ctx, db, 0, "技术研发中心", 1)
	if err != nil {
		return err
	}
	platform, err := ensureDemoDept(ctx, db, tech.ID, "平台研发部", 1)
	if err != nil {
		return err
	}
	appDev, err := ensureDemoDept(ctx, db, tech.ID, "应用研发部", 2)
	if err != nil {
		return err
	}
	ops, err := ensureDemoDept(ctx, db, 0, "运营中心", 2)
	if err != nil {
		return err
	}
	contentOps, err := ensureDemoDept(ctx, db, ops.ID, "内容运营部", 1)
	if err != nil {
		return err
	}
	userOps, err := ensureDemoDept(ctx, db, ops.ID, "用户运营部", 2)
	if err != nil {
		return err
	}

	// Posts.
	bePost, err := ensureDemoPost(ctx, db, "backend_engineer", "后端工程师", 1, "负责服务端与数据接口研发")
	if err != nil {
		return err
	}
	fePost, err := ensureDemoPost(ctx, db, "frontend_engineer", "前端工程师", 2, "负责管理后台与前端体验")
	if err != nil {
		return err
	}
	pmPost, err := ensureDemoPost(ctx, db, "product_manager", "产品经理", 3, "负责需求规划与项目推进")
	if err != nil {
		return err
	}
	opsPost, err := ensureDemoPost(ctx, db, "operations_specialist", "运营专员", 4, "负责内容运营与用户活动")
	if err != nil {
		return err
	}

	// Roles.
	managerRole, err := ensureDemoRole(ctx, db, "演示管理员", "demo_manager", "演示环境全功能角色")
	if err != nil {
		return err
	}
	operatorRole, err := ensureDemoRole(ctx, db, "演示运营", "demo_operator", "可管理字典与通知的演示角色")
	if err != nil {
		return err
	}
	viewerRole, err := ensureDemoRole(ctx, db, "演示只读", "demo_viewer", "只读浏览演示数据的角色")
	if err != nil {
		return err
	}

	var menus []models.AdminMenu
	if err := db.Order("sort ASC, id ASC").Find(&menus).Error; err != nil {
		return err
	}
	allMenuIDs := make([]uint64, 0, len(menus))
	readMenuIDs := make([]uint64, 0, len(menus))
	operatorMenuIDs := make([]uint64, 0, len(menus))
	for i := range menus {
		allMenuIDs = append(allMenuIDs, menus[i].ID)
		if menus[i].Type != models.AdminMenuTypeButton {
			readMenuIDs = append(readMenuIDs, menus[i].ID)
			operatorMenuIDs = append(operatorMenuIDs, menus[i].ID)
			continue
		}
		if strings.HasPrefix(menus[i].Permission, "dict:") || strings.HasPrefix(menus[i].Permission, "notify:") {
			operatorMenuIDs = append(operatorMenuIDs, menus[i].ID)
		}
	}
	if err := ensureDemoRoleMenus(ctx, db, managerRole.ID, allMenuIDs); err != nil {
		return err
	}
	if err := ensureDemoRoleMenus(ctx, db, viewerRole.ID, readMenuIDs); err != nil {
		return err
	}
	if err := ensureDemoRoleMenus(ctx, db, operatorRole.ID, operatorMenuIDs); err != nil {
		return err
	}

	// Primary demo account shown on the login page.
	demoUser, err := ensureDemoUser(ctx, db, username, "演示管理员", "demo@axon.esc.show", "13800000000", password)
	if err != nil {
		return err
	}
	if err := ensureDemoUserRole(ctx, db, demoUser.ID, managerRole.ID); err != nil {
		return err
	}
	if err := ensureDemoUserDept(ctx, db, demoUser.ID, platform.ID, 0); err != nil {
		return err
	}
	if err := ensureDemoUserPost(ctx, db, demoUser.ID, bePost.ID); err != nil {
		return err
	}

	// Sample accounts for richer user/organization data (share the demo password).
	samples := []struct {
		username string
		nickname string
		email    string
		mobile   string
		roleID   uint64
		deptID   uint64
		postID   uint64
	}{
		{"operator", "运营专员", "operator@axon.esc.show", "13800000001", operatorRole.ID, userOps.ID, opsPost.ID},
		{"viewer", "只读访客", "viewer@axon.esc.show", "13800000002", viewerRole.ID, contentOps.ID, pmPost.ID},
		{"zhangsan", "张三", "zhangsan@axon.esc.show", "13800000003", viewerRole.ID, platform.ID, bePost.ID},
		{"lisi", "李四", "lisi@axon.esc.show", "13800000004", viewerRole.ID, appDev.ID, fePost.ID},
	}
	for _, sample := range samples {
		if sample.username == username {
			continue
		}
		user, err := ensureDemoUser(ctx, db, sample.username, sample.nickname, sample.email, sample.mobile, password)
		if err != nil {
			return err
		}
		if err := ensureDemoUserRole(ctx, db, user.ID, sample.roleID); err != nil {
			return err
		}
		if err := ensureDemoUserDept(ctx, db, user.ID, sample.deptID, 0); err != nil {
			return err
		}
		if err := ensureDemoUserPost(ctx, db, user.ID, sample.postID); err != nil {
			return err
		}
	}

	// Dictionaries.
	if err := ensureDemoDictType(ctx, db, "notice_type", "公告类型", `{"en":"Notice Type","ko":"공지 유형"}`, "演示环境站内通知分类"); err != nil {
		return err
	}
	for _, item := range []struct {
		value string
		label string
		i18n  string
		sort  int
	}{
		{"system", "系统公告", `{"en":"System","ko":"시스템"}`, 1},
		{"activity", "运营活动", `{"en":"Activity","ko":"이벤트"}`, 2},
		{"maintenance", "维护通知", `{"en":"Maintenance","ko":"점검"}`, 3},
	} {
		if err := ensureDemoDictItem(ctx, db, "notice_type", item.value, item.label, item.i18n, item.sort); err != nil {
			return err
		}
	}
	if err := ensureDemoDictType(ctx, db, "order_status", "订单状态", `{"en":"Order Status","ko":"주문 상태"}`, "演示订单流转状态"); err != nil {
		return err
	}
	for _, item := range []struct {
		value string
		label string
		i18n  string
		sort  int
	}{
		{"pending", "待支付", `{"en":"Pending","ko":"결제 대기"}`, 1},
		{"paid", "已支付", `{"en":"Paid","ko":"결제 완료"}`, 2},
		{"shipped", "已发货", `{"en":"Shipped","ko":"배송 중"}`, 3},
		{"completed", "已完成", `{"en":"Completed","ko":"완료"}`, 4},
		{"cancelled", "已取消", `{"en":"Cancelled","ko":"취소됨"}`, 5},
	} {
		if err := ensureDemoDictItem(ctx, db, "order_status", item.value, item.label, item.i18n, item.sort); err != nil {
			return err
		}
	}
	if err := ensureDemoDictType(ctx, db, "priority", "优先级", `{"en":"Priority","ko":"우선순위"}`, "任务与工单优先级"); err != nil {
		return err
	}
	for _, item := range []struct {
		value string
		label string
		i18n  string
		sort  int
	}{
		{"low", "低", `{"en":"Low","ko":"낮음"}`, 1},
		{"medium", "中", `{"en":"Medium","ko":"보통"}`, 2},
		{"high", "高", `{"en":"High","ko":"높음"}`, 3},
		{"urgent", "紧急", `{"en":"Urgent","ko":"긴급"}`, 4},
	} {
		if err := ensureDemoDictItem(ctx, db, "priority", item.value, item.label, item.i18n, item.sort); err != nil {
			return err
		}
	}

	// Sample broadcast notifications.
	notifications := []models.SysNotify{
		{Title: "欢迎使用 Axon Admin 演示环境", Content: "这是一个公开演示环境，数据会定期重置。请在登录页使用演示账号一键填入体验完整功能。", Level: "info", Module: "demo", Link: "/welcome"},
		{Title: "演示数据已初始化", Content: "系统已创建示例部门、岗位、角色、用户、字典与通知数据，可在各管理页面查看与操作。", Level: "success", Module: "demo", Link: "/system/menu"},
		{Title: "系统维护提醒", Content: "演示环境可能进行不定期维护，维护期间页面短暂不可用属于正常现象。", Level: "warning", Module: "demo", Link: ""},
	}
	for i := range notifications {
		if err := ensureDemoNotification(ctx, db, &notifications[i], demoUser); err != nil {
			return err
		}
	}
	return nil
}

func ensureDemoDept(ctx context.Context, db *gorm.DB, parentID uint64, name string, sort int) (*models.AdminDept, error) {
	var row models.AdminDept
	err := db.Where("parent_id = ? AND name = ?", parentID, name).First(&row).Error
	if err == nil {
		return &row, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	row = models.AdminDept{ParentId: parentID, Name: name, Sort: sort, Status: models.AdminStatusEnabled}
	if err := db.Create(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func ensureDemoPost(ctx context.Context, db *gorm.DB, code, name string, sort int, remark string) (*models.AdminPost, error) {
	var row models.AdminPost
	err := db.Where("code = ?", code).First(&row).Error
	if err == nil {
		return &row, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	row = models.AdminPost{Code: code, Name: name, Sort: sort, Status: models.AdminStatusEnabled, Remark: remark}
	if err := db.Create(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func ensureDemoRole(ctx context.Context, db *gorm.DB, name, code, remark string) (*models.AdminRole, error) {
	var row models.AdminRole
	err := db.Where("code = ?", code).First(&row).Error
	if err == nil {
		return &row, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	row = models.AdminRole{Name: name, Code: code, Status: models.AdminStatusEnabled, Remark: remark, DataScope: "all"}
	if err := db.Create(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func ensureDemoRoleMenus(ctx context.Context, db *gorm.DB, roleID uint64, menuIDs []uint64) error {
	if len(menuIDs) == 0 {
		return nil
	}
	var existingIDs []uint64
	if err := db.Model(&models.AdminRoleMenu{}).Where("role_id = ?", roleID).Pluck("menu_id", &existingIDs).Error; err != nil {
		return err
	}
	existing := make(map[uint64]struct{}, len(existingIDs))
	for _, id := range existingIDs {
		existing[id] = struct{}{}
	}
	links := make([]models.AdminRoleMenu, 0, len(menuIDs))
	for _, id := range menuIDs {
		if _, ok := existing[id]; ok {
			continue
		}
		links = append(links, models.AdminRoleMenu{RoleId: roleID, MenuId: id})
	}
	if len(links) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&links).Error
}

func ensureDemoUser(ctx context.Context, db *gorm.DB, username, nickname, email, mobile, password string) (*models.AdminUser, error) {
	var user models.AdminUser
	err := db.Where("username = ?", username).First(&user).Error
	if err == nil {
		updates := map[string]any{}
		if user.Status != models.AdminStatusEnabled {
			updates["status"] = models.AdminStatusEnabled
		}
		if !crypt.VerifyPassword(password, user.PasswordHash) {
			hash, herr := crypt.HashPassword(password)
			if herr != nil {
				return nil, herr
			}
			updates["password_hash"] = hash
		}
		if len(updates) > 0 {
			if err := db.Model(&user).Updates(updates).Error; err != nil {
				return nil, err
			}
		}
		return &user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	hash, err := crypt.HashPassword(password)
	if err != nil {
		return nil, err
	}
	user = models.AdminUser{
		Username:     username,
		PasswordHash: hash,
		Nickname:     nickname,
		Email:        email,
		Mobile:       mobile,
		Status:       models.AdminStatusEnabled,
	}
	if err := db.Create(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func ensureDemoUserRole(ctx context.Context, db *gorm.DB, userID, roleID uint64) error {
	return db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.AdminUserRole{UserId: userID, RoleId: roleID}).Error
}

func ensureDemoUserDept(ctx context.Context, db *gorm.DB, userID, deptID uint64, sort int) error {
	return db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.AdminUserDept{UserId: userID, DeptId: deptID, Sort: sort}).Error
}

func ensureDemoUserPost(ctx context.Context, db *gorm.DB, userID, postID uint64) error {
	return db.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.AdminUserPost{UserId: userID, PostId: postID}).Error
}

func ensureDemoDictType(ctx context.Context, db *gorm.DB, key, name, nameI18n, remark string) error {
	var row models.SysDictType
	err := db.Where("type_key = ?", key).First(&row).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return db.Create(&models.SysDictType{
		TypeKey: key, Name: name, NameI18n: nameI18n, Remark: remark, Status: models.AdminStatusEnabled,
	}).Error
}

func ensureDemoDictItem(ctx context.Context, db *gorm.DB, dictType, value, label, labelI18n string, sort int) error {
	var row models.SysDictItem
	err := db.Where("dict_type = ? AND item_value = ?", dictType, value).First(&row).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return db.Create(&models.SysDictItem{
		DictType: dictType, ItemValue: value, Label: label, LabelI18n: labelI18n, Sort: sort, Status: models.AdminStatusEnabled,
	}).Error
}

func ensureDemoNotification(ctx context.Context, db *gorm.DB, item *models.SysNotify, creator *models.AdminUser) error {
	var count int64
	if err := db.Model(&models.SysNotify{}).Where("title = ? AND module = ?", item.Title, item.Module).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if creator != nil {
		item.CreatedBy = creator.Username
		item.CreatedById = creator.ID
	}
	return db.Create(item).Error
}

var _ = register("demo", func(app *axon.Application) seed.Seeder {
	return NewDemoSeeder(app)
})
