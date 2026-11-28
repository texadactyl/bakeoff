package slotty

import (
	"bakeoff/slotty/frames"
	"math"
	"testing"
)

func TestAddOperands(t *testing.T) {
	tests := []struct {
		name string
		add  func(*frames.Frame, int64) int
		lhs  frames.Operand
		rhs  frames.Operand
		want frames.Operand
	}{
		{"int overflow", doIadd, frames.SetOpInt64(math.MaxInt32, 1), frames.SetOpInt64(1, 1), frames.SetOpInt64(math.MinInt32, 1)},
		{"long overflow", doLadd, frames.SetOpInt64(math.MaxInt64, 2), frames.SetOpInt64(1, 2), frames.SetOpInt64(math.MinInt64, 2)},
		{"float", doFadd, frames.SetOpFloat32(1.5), frames.SetOpFloat32(2.5), frames.SetOpFloat32(4)},
		{"double", doDadd, frames.SetOpFloat64(1.5), frames.SetOpFloat64(2.5), frames.SetOpFloat64(4)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := frames.Frame{OpStack: make([]frames.Operand, 2), TOS: -1}
			push(&fr, tt.lhs)
			push(&fr, tt.rhs)
			if got := tt.add(&fr, 0); got != 1 {
				t.Errorf("instruction length = %d, want 1", got)
			}
			if fr.TOS != 0 || peek(&fr) != tt.want {
				t.Errorf("stack top = %d, operand = %+v, want 0 and %+v", fr.TOS, peek(&fr), tt.want)
			}
		})
	}
}

func TestSlotty(t *testing.T) {
	if !Slotty(2) {
		t.Fatal("Slotty failed")
	}
}
