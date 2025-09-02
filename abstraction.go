package main

import "fmt"

type (
	Car interface {
		Drive()
	}

	SportsCar struct {
		Brand string
		Model string
		HP    int
	}

	Truck struct {
		Brand     string
		LoadLimit int
	}
)

func (s SportsCar) Drive() {
	fmt.Printf("Driving a sports car: %s %s with %d HP\n", s.Brand, s.Model, s.HP)
}

func (t Truck) Drive() {
	fmt.Printf("Driving a truck: %s with load limit %d kg\n", t.Brand, t.LoadLimit)
}

func main() {
	sportsCar := SportsCar{
		Brand: "Ferrari",
		Model: "488 GTB",
		HP:    660,
	}

	truck := Truck{
		Brand:     "Isuzu",
		LoadLimit: 15000,
	}

	sportsCar.Drive()
	truck.Drive()

	fmt.Println("-----")

	var c Car

	c = sportsCar
	c.Drive()

	c = truck
	c.Drive()
}
