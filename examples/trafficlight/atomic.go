package main

import (
	"log"

	"github.com/iscar-ucm/xdevs.go/pkg/modeling"
)

const (
	STATE_GREEN  = "Green"
	STATE_YELLOW = "Yellow"
	STATE_RED    = "Red"
)

type TrafficLight struct {
	modeling.Atomic
	greenTime  float64
	yellowTime float64
	redTime    float64
	state      TraffictLightState
	outPort    modeling.Port
}
type TraffictLightState struct {
	state    string
	leftTime float64
}

func NewTrafficLight(name string, greenTime float64, yellowTime float64, redTime float64) *TrafficLight {
	t := &TrafficLight{
		modeling.NewAtomic(name),
		greenTime,
		yellowTime,
		redTime,
		TraffictLightState{STATE_GREEN, greenTime},
		modeling.NewPort("state", make([]TraffictLightState, 0))}
	t.AddOutPort(t.outPort)
	return t
}

func (t *TrafficLight) Initialize() {
	t.HoldIn(STATE_GREEN, t.greenTime)
}

func (t *TrafficLight) DeltInt() {
	log.Println(t.outPort.GetValues())
	switch t.state.state {
	case STATE_GREEN:
		t.state = TraffictLightState{STATE_YELLOW, t.yellowTime}
		t.HoldIn(STATE_YELLOW, t.yellowTime)
	case STATE_YELLOW:
		t.state = TraffictLightState{STATE_RED, t.redTime}
		t.HoldIn(STATE_RED, t.redTime)
	case STATE_RED:
		t.state = TraffictLightState{STATE_GREEN, t.greenTime}
		t.HoldIn(STATE_GREEN, t.greenTime)
	}
}

func (t *TrafficLight) DeltExt(e float64) {
	return
}

func (t *TrafficLight) DeltCon(e float64) {
	return
}

func (t *TrafficLight) Lambda() {
	t.outPort.AddValue(t.state)
}

func (t *TrafficLight) getOutPort() modeling.Port {
	return t.outPort
}
