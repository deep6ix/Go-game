package systems

// Package systems defines the interfaces and implementations for various
// controllable hardware systems within the greenhouse simulation, such as
// lighting, irrigation, and climate control.

import (
	"fmt"
	"log"
)

// Controller is the interface that all hardware systems must implement.
// It provides a standard way for agents to interact with different systems.
type Controller interface {
	// Status returns the current status of the controller.
	Status() string
	// TurnOn activates the controller.
	TurnOn() error
	// TurnOff deactivates the controller.
	TurnOff() error
}

// Lighting represents a lighting system in the greenhouse.
type Lighting struct {
	Name   string
	IsOn   bool
	Watts  int
	Lumens int
}

// NewLighting creates a new lighting system controller.
func NewLighting(name string) *Lighting {
	log.Printf("SYSTEM: Initializing lighting system '%s'\n", name)
	return &Lighting{
		Name:   name,
		IsOn:   false,
		Watts:  600,
		Lumens: 90000,
	}
}

// Status returns the current status of the lighting system.
func (l *Lighting) Status() string {
	if l.IsOn {
		return fmt.Sprintf("Lighting '%s' is ON (%d W, %d lm)", l.Name, l.Watts, l.Lumens)
	}
	return fmt.Sprintf("Lighting '%s' is OFF", l.Name)
}

// TurnOn turns the lights on.
func (l *Lighting) TurnOn() error {
	if !l.IsOn {
		log.Printf("SYSTEM: Turning ON lighting system '%s'\n", l.Name)
		l.IsOn = true
	}
	return nil
}

// TurnOff turns the lights off.
func (l *Lighting) TurnOff() error {
	if l.IsOn {
		log.Printf("SYSTEM: Turning OFF lighting system '%s'\n", l.Name)
		l.IsOn = false
	}
	return nil
}
