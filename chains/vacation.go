package chains


import (
	"log"
	"context"
	"errors"
	"strings"
	"os"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/prompts"
	"golang.org/x/exp/slices"
)
var Vacations []*Vacation

func GetVacationFromDb(id uuid.UUID) (Vacation, error) {
	idx := slices.IndexFunc(Vacations, func(v *Vacation) bool {
		return v.Id == id
	})
	if idx == -1 {
		return Vacation{}, errors.New("vacation idea not found")
	}
	return *Vacations[idx], nil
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
	apiKey := os.Getenv("GOOGLE_API_KEY")
	log.Println("GOOGLE_API_KEY:", apiKey)
	if apiKey == "" {
		log.Printf("GOOGLE_API_KEY environment variable not set")
	}
	llm, err := googleai.New(
		ctx, 
		googleai.WithAPIKey(apiKey),
		googleai.WithDefaultModel("models/gemini-2.0-flash-lite-001"),
	)

	if err != nil {
		log.Printf("failed to create Googleai client: %v", err)
		return
	}

	system_message_prompt_string := "You are a travel agent that will help me create a vacation idea \n" +
		"I will provide you with season, my budget and hobbies \n" +
		"My favorite season is {{.season}}. \n" +
		"My hobbies are {{.hobbies}}. \n" +
		"My budget is {{.budget}} dollars. \n"

	system_message_prompt := prompts.NewSystemMessagePromptTemplate(system_message_prompt_string, []string{"season", "hobbies", "budget"})
	
	human_message := "write a travel itenerary for me"
	human_message_prompt := prompts.NewHumanMessagePromptTemplate(human_message, []string{})

	chat_prompt := prompts.NewChatPromptTemplate([]prompts.MessageFormatter{system_message_prompt, human_message_prompt})

	vals := map[string]any{
		"season": season,
		"budget": budget,
		"hobbies": strings.Join(hobbies, ", "),
	}

	msgs, err := chat_prompt.FormatMessages(vals)
	if err != nil {
		log.Printf("failed to format messages: %v", err)
		return
	}

	content := []llms.MessageContent{
		llms.TextParts(msgs[0].GetType(), msgs[0].GetContent()),
		llms.TextParts(msgs[1].GetType(), msgs[1].GetContent()),
	}

	completion, err := llm.GenerateContent(ctx, content)
	if err != nil {
		log.Printf("failed to generate content %v", err)
		return
	}

	v.Idea = completion.Choices[0].Content
	v.Completed = true
	log.Printf("Generated vacation idea for ID: %s", id)
}