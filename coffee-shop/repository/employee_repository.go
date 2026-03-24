package repository

import (
	"coffee-shop/config"
	"coffee-shop/models"
)

func GetAllEmployees() ([]models.Employee, error) {
	var employees []models.Employee
	result := config.DB.Find(&employees)
	return employees, result.Error
}

func GetEmployeeByName(name string) (models.Employee, error) {
	var employee models.Employee
	result := config.DB.Where("name = ?", name).First(&employee)
	return employee, result.Error
}

func GetEmployeeByDocumentNumber(documentNumber int) (models.Employee, error) {
	var employee models.Employee
	result := config.DB.Where("document_number = ?", documentNumber).First(&employee)
	return employee, result.Error
}

func CreateEmployee(employee *models.Employee) error {
	result := config.DB.Create(employee)
	return result.Error
}

func UpdateEmployee(documentNumber int, updated *models.Employee) (models.Employee, error) {
	var employee models.Employee
	if err := config.DB.Where("document_number = ?", documentNumber).First(&employee).Error; err != nil {
		return employee, err
	}

	config.DB.Model(&employee).Updates(updated)
	return employee, nil
}

func DeleteEmployee(documentNumber int) error {
	result := config.DB.Where("document_number = ?", documentNumber).Delete(&models.Employee{})
	return result.Error
}
