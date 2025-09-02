package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func IndexPage(c *gin.Context) {

	c.HTML(http.StatusOK, "index.html", nil)

}

func IndicatorsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "indicators.html", nil)
}

func OperationsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "operations.html", nil)
}
func TransactionsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "transactions.html", nil)
}
func PlanPage(c *gin.Context) {
	c.HTML(http.StatusOK, "plan.html", nil)
}
func ProjectPage(c *gin.Context) {
	c.HTML(http.StatusOK, "project.html", nil)
}

func ReportsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "reports.html", nil)
}
func LoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}
