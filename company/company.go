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
