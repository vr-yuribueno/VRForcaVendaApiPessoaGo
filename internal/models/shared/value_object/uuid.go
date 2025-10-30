package valueobjects

import (
	"github.com/google/uuid"
)

type ID uuid.UUID

func NewID(value string) (ID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return ID(uuid.Nil), err
	}
	return ID(parsed), nil
}

func GenerateID() ID {
	return ID(uuid.New())
}

func (i ID) String() string {
	return uuid.UUID(i).String()
}

func (i ID) IsZero() bool {
	return i == ID(uuid.Nil)
}

func (i ID) MarshalJSON() ([]byte, error) {
	return []byte(`"` + i.String() + `"`), nil
}

func (i *ID) UnmarshalJSON(data []byte) error {
	s := string(data)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}

	parsed, err := NewID(s)
	if err != nil {
		return err
	}
	*i = parsed
	return nil
}
