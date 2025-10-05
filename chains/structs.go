package chains

import (
	"github.com/google/uuid"
)

type Vacation struct {
	Id int		uuid.UUID 	`json:"id"`
	Completed 	bool		`json:"completed"`
	Idea		string		`json:"idea"`
}