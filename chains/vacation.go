package chains

var Vacations []*Vacation

func GetVacationFromDb(id uuid.UUID) (Vacation, error) {

}

func GenerateVacationIdeaChange(id uuid.UUID, budget int, hobbies []string){
	log.Printf("Generating vacation idea for ID: %s", id)
}