package main

import (
	"encoding/json"
	"fmt"
)

type AppError interface {
	SetLocationFile(string)
	SetLocationLine(int)
	SetPayLoad(interface{})

	GetLocationFile() string
	GetLocationLine() int
	GetPayLoad() interface{}

	Error() string
}

type UserNotFound struct {
	HasError     bool
	PayLoad      interface{}
	LocationFile string
	LocationLine int
}

func (e *UserNotFound) SetLocationFile(file string) {
	e.LocationFile = file
}
func (e *UserNotFound) SetLocationLine(line int) {
	e.LocationLine = line
}
func (e *UserNotFound) SetPayLoad(pay_load interface{}) {
	e.PayLoad = pay_load
}

func (e *UserNotFound) GetLocationFile() string {
	return e.LocationFile
}
func (e *UserNotFound) GetLocationLine() int {
	return e.LocationLine
}
func (e *UserNotFound) GetPayLoad() interface{} {
	return e.PayLoad
}
func (e *UserNotFound) Error() string { return ToJsonString(e) }

type Result struct {
	Error   bool
	Msg     string
	Payload interface{}
}

func (t Result) String() string { return ToJsonString(t) }

func ToJsonString(t any) string {
	var r string = "{}"
	b, err := json.Marshal(t)
	if err != nil {
		fmt.Println("toJsonString,", err)
	} else {
		r = string(b)
	}

	return r
}
