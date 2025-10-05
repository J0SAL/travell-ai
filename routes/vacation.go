package routes

import (
	"net/http"
	"github.com/j0sal/langchaingo/chains"
	
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func generateVacation(r GenerateVacationIdeaRequest) GenerateVacationIdeaResponse {
	id := uuid.New()
	go chains.GenerateVacationIdeaChange(id, r.Budget, r.FavoriteSeason, r.Hobbies)

	return GenerateVacationIdeaResponse{
		Id: id,
		Completed: false,
	}
}

func getVacation(id uuid.UUID) (GetVacationIdeaReposnse, error) {
	v, err := chains.GetVacationFromDb(id)
	if err != nil {
		return GetVacationIdeaReposnse{}, err
	}
	return GetVacationIdeaReposnse{
		Id: v.Id,
		Completed: v.Completed,
		Idea: v.Idea,
	}, nil
}

func GetVacationRouter(router *gin.Engine) *gin.Engine{
	registrationRoutes := router.Group("/vacation")
	
	registrationRoutes.POST("/create", func(c *gin.Context){
		var req GenerateVacationIdeaRequest
		err := c.BindJSON(&req)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		} else {
			c.JSON(http.StatusOK, generateVacation(req))
		}
	})

	registrationRoutes.GET("/:id", func(c *gin.Context){
		id, err := uuid.Parse(c.Param("id"))

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		} else {
			resp, err := getVacation(id)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get vacation idea"})
			}else{
				c.JSON(http.StatusOK, resp)
			}
		}
	})
	return router
}