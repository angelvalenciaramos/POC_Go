package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

type Employee struct {
	EmployeeID     uint     `json:"employee_id" gorm:"primaryKey;autoIncrement"`
	Name           string   `json:"name" gorm:"not null"`
	LastName       string   `json:"lastName" gorm:"not null"`
	DocumentNumber int      `json:"documentNumber" gorm:"not null;unique"`
	Birthdate      DateOnly `json:"birthDate" gorm:"column:birth_date"`
}

func (Employee) TableName() string {
	return "employee"
}

type DateOnly time.Time

func (d *DateOnly) UnmarshalJSON(b []byte) error {
	s := string(b)
	s = s[1 : len(s)-1] // Remove quotes
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return err
	}
	*d = DateOnly(t)
	return nil
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(d).Format("2006-01-02") + `"`), nil
}

func (d *DateOnly) Scan(value interface{}) error {
	if t, ok := value.(time.Time); ok {
		*d = DateOnly(t)
		return nil
	}
	return fmt.Errorf("cannot scan %T into DateOnly", value)
}

func (d DateOnly) Value() (driver.Value, error) {
	return time.Time(d), nil
}
