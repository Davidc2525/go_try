package main

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/Davidc2525/go_try/try"
)

func TestTry(t *testing.T) {

	var v *Result = try.TryArgs[[]string, *Result](
		[]string{"gene"},
		//func to make a task
		func(a []string) (*Result, error) {
			//do work
			if a[0] != "david" {
				_, f, l, _ := runtime.Caller(0)
				e := &UserNotFound{}
				e.SetLocationFile(f)
				e.SetLocationLine(l)
				e.SetPayLoad(fmt.Sprintf("el usuario %s no existe", a[0]))

				return nil, e
			}
			return &Result{Payload: []any{a}}, nil

		},
		//func to process error
		func(e error, a []string) *Result {
			t.Logf("error %v \n", e)
			if e, ok := e.(AppError); ok {

				t.Logf("error tipe %T\n", e)
				d := &Result{Error: true, Msg: "user not found:" + a[0] + " " + e.GetLocationFile()}
				return d

			} else {
				return &Result{Error: true, Msg: e.Error()}
			}

		},
	)
	t.Logf("try result: %s t:%T\n", v, v)

}
