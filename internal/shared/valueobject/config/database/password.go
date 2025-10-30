package database

type DatabasePassword string

func NewDatabasePassword(password string) (DatabasePassword, error) {
	return DatabasePassword(password), nil
}

func (p DatabasePassword) String() string {
	return string(p)
}
