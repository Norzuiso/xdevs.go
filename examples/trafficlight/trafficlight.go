package main

import (
	"github.com/iscar-ucm/xdevs.go/pkg/modeling"
	"github.com/iscar-ucm/xdevs.go/pkg/simulation"
)

func main() {
	greenTime := 10.0
	yellowTime := 2.0
	redTime := 8.0

	trafficLight := NewTrafficLight("Traffic Light A", greenTime, yellowTime, redTime)

	coupled := modeling.NewCoupled("Traffic Light coupled")
	coupled.AddComponent(trafficLight)
	clock := simulation.NewClock(0.0)
	coordinator := simulation.NewCoordinator(clock, coupled)

	coordinator.Initialize()
	coordinator.SimulateIterations(50)
}
