package database

import "fmt"

type DatabaseName string

func NewDatabaseName(name string) (DatabaseName, error) {
	if name == "" {
		return "", fmt.Errorf("database name cannot be empty")
	}
	return DatabaseName(name), nil
}

func (n DatabaseName) String() string {
	return string(n)
}
