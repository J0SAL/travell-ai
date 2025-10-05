package chains


import (
	"log"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)
var Vacations []*Vacation

func GetVacationFromDb(id uuid.UUID) (Vacation, error) {
	idx := slices.IndexFunc(vacations, func(v *Vacation) bool {
		return v.Id == id
	})
	if idx == -1 {
		return Vacation{}, errors.New("vacation idea not found")
	}
	return *vacations[idx], nil
}

func GenerateVacationIdeaChange(id uuid.UUID, budget int, season string, hobbies []string){
	log.Printf("Generating vacation idea for ID: %s", id)

	v := &Vacation{
		Id: id,
		Completed: false,
		Idea: "",
	}
	Vacations = append(Vacations, v)
	ctx := context.Background()
	llm, err := openai.New()

	if err != nil {
		log.Fatalf("failed to create OpenAI client: %v", err)
		return
	}

	system_message_prompt_string := "You are a travel agent that will help me create a vacation idea \n" +
		"I will provide you with my budget and hobbies \n" +
		"My favorite season is {{.season}}. \n" +
		"My hobbies are {{.hobbies}}. \n" +
		"My budget is {{.budget}} dollars. \n"

	system_message_prompt := promps.NewSystemMessagePromptTemplate(system_message_prompt_string, []string{"season", "hobbies", "budget"})
	
	human_message := "write a travel itenerary for me"
	human_message_prompt := prompts.NewHumanMessagePromptTemplate(human_message, []string{})

	chat_prompt := prompts.NewChatPromptTemplate([]prompts.MessageFomrmatter{system_message_prompt, human_message_prompt})

	vals := map[string]any{
		"season": season,
		"hobbies": string.Join(hobbies, ", "),
		"budget": budget,
	}

	msgs, err := chat_prompt.FormatMessages(vals)
	if err != nil {
		log.Printf("failed to format messages: %v", err)
		return
	}

	content := llms.MessageContent{
		llms.TextParts(msgs[0].GetType, msgs[0].GetContent()),
		llms.TextParts(msgs[1].GetType, msgs[0].GetContent()),
	}

	completion, err := llm.GenerateContent(ctx, content)
	if err != nil {
		log.Printf("failed to generate content: %v", err)
		return
	}

	v.Idea = completion.Choices[0].Content
	v.Completed = true
	log.Printf("Generated vacation idea for ID: %s", id)
}