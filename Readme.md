# Go Vacation Planner API

A REST API service that generates personalized vacation ideas based on your preferences using Google's Gemini AI model.

## Learning Journey & Technical Insights
- Learned about Go's context management for API requests
- Integration with Google's Gemini model
- Understanding content generation patterns
- Building RESTful endpoints with Gin framework
- Asynchronous processing for AI responses

## Prerequisites

- Go 1.24.5 or higher
- Google AI API Key

## Setup

1. Clone the repository
2. Set your Google AI API key as an environment variable:
```sh
export GOOGLE_API_KEY=your_api_key_here
```

3. Install dependencies:
```sh
go mod download
```

4. Run the server:
```sh
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Generate Vacation Idea

Creates a new vacation idea based on your preferences.

```sh
POST /vacation/create
```

Request body:
```json
{
    "favorite_season": "summer",
    "hobbies": ["surfing", "running"],
    "budget": 1000
}
```

Response:
```json
{
    "id": "uuid-string",
    "completed": false
}
```

### Get Vacation Idea

Retrieves the generated vacation idea.

```sh
GET /vacation/{id}
```

Response:
```json
{
    "id": "uuid-string",
    "completed": true,
    "idea": "vacation itinerary text"
}
```

## Example Usage

Generate a vacation idea:
```sh
curl -X POST -H "Content-type: application/json" \
    -d '{"favorite_season": "summer", "hobbies": ["surfing","running"], "budget":1000}' \
    http://localhost:8080/vacation/create
```

Get the generated idea:
```sh
curl -X GET -H "Content-type: application/json" \
    http://localhost:8080/vacation/{id}
```

## Project Structure

- `main.go` - Server entry point
- `routes/` - API route handlers and request/response structures
- `chains/` - Business logic and AI integration

## Dependencies

- [gin-gonic/gin](https://github.com/gin-gonic/gin) - Web framework
- [tmc/langchaingo](https://github.com/tmc/langchaingo) - LangChain Go implementation
- [google/uuid](https://github.com/google/uuid) -