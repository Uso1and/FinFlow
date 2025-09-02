package main

import (
	"finFlow/internal/app/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("template/*")

	r.Static("static", "./static")

	r.GET("/", handlers.IndexPage)
	r.GET("/indicators", handlers.IndicatorsPage)
	r.GET("/operations", handlers.OperationsPage)
	r.GET("/transactions", handlers.TransactionsPage)
	r.GET("/plan", handlers.PlanPage)
	r.GET("/project", handlers.ProjectPage)
	r.GET("/reports", handlers.ReportsPage)

	r.GET("/login", handlers.LoginPage)

	r.Run(":8080")
}
