package po

import (
	"gorm.io/gorm"
)

type Role struct {
	gorm.Model
	RoleName string `gorm:"column:role_name"`
	IsActive bool   `gorm:"column:is_active; type:boolean"`
	Roles    []Role `gorm:"many2many:go_user_roles"`
}

func (r *Role) TableName() string {
	return "go_db_role"
}
