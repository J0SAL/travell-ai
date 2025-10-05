package chains

import uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"

type Vacation struct {
	Id int		uuid.UUID `json:"id"`
	Completed 	bool	`json:"completed"`
	Idea		string	`json:"idea"`
}