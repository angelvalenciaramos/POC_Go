// handlers  are like controllers
package handlers

import (
	"coffee-shop/models"
	"coffee-shop/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Context is the most important part of gin. It allows us to pass variables between middleware, manage the flow,
// validate the JSON of a request and render a JSON response for example.
func GetAllEmployees(c *gin.Context) {
	employees, err := repository.GetAllEmployees()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, employees)
}

func GetEmployeeByDocumentNumber(c *gin.Context) {
	documentNumberStr := c.Param("document_number")
	documentNumber, err := strconv.Atoi(documentNumberStr) //Cast it to number
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document number"})
		return
	}

	employee, err := repository.GetEmployeeByDocumentNumber(documentNumber)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	c.JSON(http.StatusOK, employee)
}

func GetEmployeeByName(c *gin.Context) {
	name := c.Param("name")
	employee, err := repository.GetEmployeeByName(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}
	c.JSON(http.StatusOK, employee)
}

func CreateEmployee(c *gin.Context) {
	var employees []models.Employee
	if err := c.ShouldBindJSON(&employees); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for _, employee := range employees {
		if err := repository.CreateEmployee(&employee); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusCreated, employees)
}

func UpdateEmployee(c *gin.Context) {
	documentNumberStr := c.Param("document_number")
	documentNumber, err := strconv.Atoi(documentNumberStr)

	var updated models.Employee
	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	employee, err := repository.UpdateEmployee(documentNumber, &updated)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, employee)
}

func DeleteEmployee(c *gin.Context) {
	documentNumberStr := c.Param("document_number")
	documentNumber, err := strconv.Atoi(documentNumberStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document number"})
		return
	}

	if err := repository.DeleteEmployee(documentNumber); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
