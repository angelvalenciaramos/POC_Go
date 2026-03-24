package routes

import (
	"coffee-shop/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	employees := r.Group("/employees")
	{
		employees.GET("", handlers.GetAllEmployees)
		employees.GET("getByDocumentNumber/:document_number", handlers.GetEmployeeByDocumentNumber)
		employees.GET("getByName/:name", handlers.GetEmployeeByName)
		employees.POST("addEmployee/", handlers.CreateEmployee)
		employees.PUT("update/:document_number", handlers.UpdateEmployee)
		employees.DELETE("delete/:document_number", handlers.DeleteEmployee)
	}

}
