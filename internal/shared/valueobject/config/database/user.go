package database

import "fmt"

type DatabaseUser string

func NewDatabaseUser(user string) (DatabaseUser, error) {
	if user == "" {
		return "", fmt.Errorf("database user cannot be empty")
	}
	return DatabaseUser(user), nil
}

func (u DatabaseUser) String() string {
	return string(u)
}
