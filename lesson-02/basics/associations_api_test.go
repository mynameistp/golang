package basics

import (
	"testing"

	"github.com/mynameistp/golang/lesson-02/testutil"
)

// TestAssociationsAPI demonstrates Association API operations for Many-to-Many relationships
// This test covers:
// 1. Count: Count associations
// 2. Find: Find associations
// 3. Replace: Replace all associations with new ones
// 4. Delete: Remove specific associations
// 5. Clear: Remove all associations

func TestAssociationsAPI(t *testing.T) {
	db := testutil.NewTestDB(t, "associations-api.db")

	// AutoMigrate creates the tables and the many2many join table (user_roles)
	if err := db.AutoMigrate(&user{}, &profile{}, &order{}, &orderItem{}, &product{}, &role{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 清空上次运行的残留数据，保证测试可重复执行
	// 顺序：先删子表（profiles），再删父表（users），避免外键约束报错
	if err := db.Exec("DELETE FROM user_roles").Error; err != nil {
		t.Fatalf("clear user_roles: %v", err)
	}
	if err := db.Exec("DELETE FROM profiles").Error; err != nil {
		t.Fatalf("clear profiles: %v", err)
	}
	if err := db.Exec("DELETE FROM users").Error; err != nil {
		t.Fatalf("clear users: %v", err)
	}
	if err := db.Exec("DELETE FROM roles").Error; err != nil {
		t.Fatalf("clear roles: %v", err)
	}

	roles := []role{
		{Name: "admin", Description: "系统管理员，拥有所有权限"},
		{Name: "editor", Description: "编辑者，可以创建和编辑内容"},
		{Name: "viewer", Description: "查看者，只能查看内容"},
	}

	alice := user{
		Name:  "Alice",
		Email: "alice@example.com",
		Profile: profile{
			Nickname: "阿狸",
			Phone:    "13800000000",
			Address:  "上海市徐汇区漕河泾开发区",
		},
	}

	// if err := db.Session(&gorm.Session{FullSaveAssociations: true}).Create(&alice).Error; err != nil {
	// 	t.Fatalf("create alice: %v", err)
	// }

	// charlie := user{
	// 	Name:  "Charlie",
	// 	Email: "charlie@example.com",
	// }
	// if err := db.Create(&charlie).Error; err != nil {
	// 	t.Fatalf("create charlie: %v", err)
	// }
	if err := db.Model(&alice).Association("Roles").Append(&roles[0], &roles[1]); err != nil {
		t.Fatalf("append roles: %v", err)
	}

}
