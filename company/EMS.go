package company

import (
	"fmt"
	"sort"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours: %.1f | Pay: %.2f",
		p.ID, p.Name, p.HourlyRate, p.HoursWorked, p.HourlyRate*p.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees.")
		return
	}
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		fmt.Println(c.employees[id].GetDetails())
	}
}

func Run() {
	fmt.Println("\n=== Company ===")
	c := NewCompany()

	add := func(id uint64, e Employee) {
		if err := c.AddEmployee(id, e); err != nil {
			fmt.Println("Error:", err)
		}
	}
	add(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 450000})
	add(2, PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 3000, HoursWorked: 40})
	add(3, FullTimeEmployee{ID: 3, Name: "Madina", MonthlySalary: 520000})
	add(2, PartTimeEmployee{ID: 2, Name: "Duplicate", HourlyRate: 1000, HoursWorked: 5}) // same ID -> error

	c.ListEmployees()
}
