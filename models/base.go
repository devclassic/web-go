package models

type Model struct {
	ID      uint `gorm:"primaryKey;autoIncrement"`
	Created uint `gorm:"autoUpdateTime:milli"`
	Updated uint `gorm:"autoUpdateTime:milli"`
}
