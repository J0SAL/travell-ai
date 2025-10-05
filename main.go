package main

import (
	"github.com/gin-gonic/gin"
	"github.com/j0sal/langchaingo/routes"
)

func main() {
	r := gin.Default()
	routes.GetVacationRouter(r)
	r.Run()
}