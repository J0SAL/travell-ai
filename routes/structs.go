package routes

import (
	"github.com/google/uuid"
)

// getting user input for vacation idea generation
type GenerateVacationIdeaRequest struct {
	FavoriteSeason	string 		`json:"favorite_season"`
	Hobbies			[]string 	`json:"hobbies"`
	Budget			int			`json:"budget"`
}

// response after generating vacation idea
type GenerateVacationIdeaResponse struct {
	Id 			uuid.UUID	`json:"id"`
	Completed 	bool		`json:"completed"`
}

type GetVacationIdeaReposnse struct {
	Id 			uuid.UUID 	`json:"id"`
	Completed 	bool		`json:"completed"`
	Idea		string		`json:"idea"`
}