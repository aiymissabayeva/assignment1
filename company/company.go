package company

import "fmt"

type Employee interface {
	GetDetails() string
}
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full time employee: ID: %d, Name: %s, "+
		"Monthly Salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	salary := p.HourlyRate * p.HoursWorked
	return fmt.Sprintf("Part time employee: ID: %d, Name: %s, Hourly Rate: %.2f, "+
		"Hours Worked: %.2f, Salary: %.2f", p.ID, p.Name, p.HourlyRate, p.HoursWorked, salary)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		make(map[uint64]Employee),
	}
}
