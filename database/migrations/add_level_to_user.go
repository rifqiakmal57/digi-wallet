package migrations

import (
	"gorm.io/gorm"
)

func AddLevelToUser() *Migration {
	return &Migration{
		ID: "20230828_add_level_to_user",
		Migrate: func(tx *gorm.DB) error {
			type User struct {
				Level int `gorm:"default:1;not null"`
			}
			return tx.Migrator().AddColumn(&User{}, "Level")
		},
		Rollback: func(tx *gorm.DB) error {
			return tx.Migrator().DropColumn("users", "Level")
		},
	}
}
