package domain

type AuthUser struct {
	ID       uint
	Email    string
	Password string
	RoleID   int  `gorm:"column:id_role"`
	IsActive bool `gorm:"column:is_active"`
}

func (AuthUser) TableName() string {
	return "users"
}
