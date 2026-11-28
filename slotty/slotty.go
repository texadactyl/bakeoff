package slotty

import (
	"bakeoff/slotty/frames"
	"bakeoff/slotty/object"
	"math"
)

func gfunc(params []any) any {
	return params[0]
}

func push(fr *frames.Frame, slot frames.Operand) {
	fr.TOS++
	fr.OpStack[fr.TOS] = slot
}

func pop(fr *frames.Frame) frames.Operand {
	slot := fr.OpStack[fr.TOS]
	fr.TOS--
	return slot
}

func peek(fr *frames.Frame) frames.Operand {
	return fr.OpStack[fr.TOS]
}

func doIadd(fr *frames.Frame, _ int64) int {
	v2 := frames.GetOpInt32(pop(fr))
	v1 := frames.GetOpInt32(pop(fr))
	push(fr, frames.SetOpInt64(int64(v1+v2), 1))
	return 1
}

func doLadd(fr *frames.Frame, _ int64) int {
	v2 := frames.GetOpInt64(pop(fr))
	v1 := frames.GetOpInt64(pop(fr))
	push(fr, frames.SetOpInt64(v1+v2, 2))
	return 1
}

func doFadd(fr *frames.Frame, _ int64) int {
	rhs := frames.GetOpFloat32(pop(fr))
	lhs := frames.GetOpFloat32(pop(fr))
	push(fr, frames.SetOpFloat32(lhs+rhs))
	return 1
}

func doDadd(fr *frames.Frame, _ int64) int {
	rhs := frames.GetOpFloat64(pop(fr))
	lhs := frames.GetOpFloat64(pop(fr))
	push(fr, frames.SetOpFloat64(lhs+rhs))
	return 1
}

func doDup(fr *frames.Frame, _ int64) int {
	tosItem := peek(fr)
	push(fr, tosItem)
	return 1
}

func doDup2(fr *frames.Frame, _ int64) int {
	top := pop(fr)
	next := peek(fr)
	push(fr, top)
	push(fr, next)
	push(fr, top)
	return 1
}

func Slotty(numLoops int) bool {
	var slot frames.Operand
	var emptyOpStack []frames.Operand
	var fr frames.Frame
	var pi64 = 3.14
	var pi64p1 = 4.14
	var one32 float32 = 1.0
	var one64 = 1.0
	var pi32 = float32(3.14)
	var i32max = int32(math.MaxInt32 - 1)
	var i32one = int32(1)

	for range 10 {
		emptyOpStack = append(emptyOpStack, frames.SetOpInt64(0, 1))
	}
	var locals []frames.Operand

	for ix := range numLoops {

		fr = frames.Frame{OpStack: emptyOpStack, Locals: locals, TOS: -1}

		// doIadd
		push(&fr, frames.SetOpInt32(i32max, 1))
		push(&fr, frames.SetOpInt32(i32one, 1))
		doIadd(&fr, 0)
		slot = pop(&fr)

		// doLadd
		push(&fr, frames.SetOpInt64(math.MaxInt64-1, 2))
		push(&fr, frames.SetOpInt64(1, 2))
		doLadd(&fr, 0)
		slot = pop(&fr)

		// doFadd
		push(&fr, frames.SetOpFloat32(pi32))
		push(&fr, frames.SetOpFloat32(one32))
		doFadd(&fr, 0)
		slot = pop(&fr)

		// doDadd
		push(&fr, frames.SetOpFloat64(pi64))
		push(&fr, frames.SetOpFloat64(one64))
		doDadd(&fr, 0)
		slot = pop(&fr)

		if ix&0x1 == 0 {
			// doDup
			push(&fr, frames.SetOpFloat64(pi64))
			doDup(&fr, 0)
			slot = pop(&fr)
			slot = pop(&fr)

			// doDup2
			push(&fr, frames.SetOpFloat64(pi64))
			push(&fr, frames.SetOpFloat64(pi64p1))
			doDup2(&fr, 0)
			slot = pop(&fr)
			slot = pop(&fr)
			slot = pop(&fr)
			slot = pop(&fr)

			// G function
			var thing any
			thing = gfunc([]any{thing})
		}

		// Object
		obj := &object.Object{X: 1, Y: 2, Z: 3}
		push(&fr, frames.SetOpObj(obj))
		slot = pop(&fr)
		obj = frames.GetOpObj(slot)

	} // for ix := range numLoops

	// Success!
	return true
}
