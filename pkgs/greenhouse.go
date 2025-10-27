package greenhouse

import "Go-game/pkgs/systems"

// Package greenhouse provides the main functionality for managing the greenhouse
// environment, including the integration of agents, plants, and environmental controls.
// It serves as the core module for a Go game that simulates an automated greenhouse controlled environment system.

// Greenhouse represents the entire simulated environment.
// It holds the state of all plants, the environmental conditions,
// and the control systems that manage the environment.
type Greenhouse struct {
	// Other fields like plants, agents, etc. will go here.

	// Systems is a map of different controllable systems in the greenhouse.
	// We use an interface to allow for different implementations of controllers.
	Systems map[string]systems.Controller
}

// New creates and initializes a new Greenhouse simulation.
func New() *Greenhouse {
	gh := &Greenhouse{
		Systems: make(map[string]systems.Controller),
	}
	// Add a default lighting system
	gh.Systems["main_lighting"] = systems.NewLighting("Main Bay")
	return gh
}
