package main

import (
	"fmt"
	"errors"
	"strings"
	"time"
)

type Manufacturer struct {
	ID string
	Name string
	Country string
	Foundation int
}

func NewManufacturer(id, name, country string, foundation int) (Manufacturer, error) {
	manufacturer := Manufacturer{ID: id, Name: name, Country: country, Foundation: foundation}

	if len(strings.TrimSpace(id)) == 0 {
		return Manufacturer{}, errors.New("Manufacturer id cannot be empty")
	}

	if len(strings.TrimSpace(name)) == 0 {
		return Manufacturer{}, errors.New("Manufacturer name cannot be empty")
	}

	currentYear := time.Now().Year()

	if foundation <= 0 {
		return Manufacturer{}, errors.New("foundation year must be greater than zero")
	}

	if foundation > currentYear {
		return Manufacturer{}, errors.New("foundation year cannot be in the future")
	}

	return manufacturer, nil

}

func main() {
	m, err := NewManufacturer("suzuki", "Suzuki", "Japão", 1909)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(m)
}

