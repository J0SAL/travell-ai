package main

import (
	"github.com/gin-gonic/gin"
	"langchaingo/routes"
)

func main() {
	r := gin.Default()
	routes,GetVacationRouter(r)
	r.Run()
}