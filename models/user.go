package models

type UserID = int

type User struct {
	ID           UserID
	Username     string `gorm: "uniqueIndex; not null"`
	PasswordHash string `json:"-"`
	Role         string
}
