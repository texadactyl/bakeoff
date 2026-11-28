package frames

import (
	"bakeoff/slotty/object"
	"math"
	"testing"
)

func TestSetOpInt(t *testing.T) {
	tests := []struct {
		name       string
		value      int64
		int32Value int32
		int16Value int16
		int8Value  int8
	}{
		{"zero", 0, 0, 0, 0},
		{"positive", 127, 127, 127, 127},
		{"negative", -129, -129, -129, 127},
		{"narrowing", 0x100008080, 32896, -32640, -128},
		{"max", math.MaxInt64, -1, -1, -1},
		{"min", math.MinInt64, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slot := SetOpInt64(tt.value, 2)
			if slot != (Operand{Int: tt.value, Cat: 2}) {
				t.Fatalf("SetOpInt(%d, 2) = %+v", tt.value, slot)
			}
			if got := GetOpInt64(slot); got != tt.value {
				t.Errorf("GetOpInt64 = %d, want %d", got, tt.value)
			}
			if got := GetOpInt32(slot); got != tt.int32Value {
				t.Errorf("GetOpInt32 = %d, want %d", got, tt.int32Value)
			}
			if got := GetOpInt16(slot); got != tt.int16Value {
				t.Errorf("GetOpInt16 = %d, want %d", got, tt.int16Value)
			}
			if got := GetOpInt8(slot); got != tt.int8Value {
				t.Errorf("GetOpInt8 = %d, want %d", got, tt.int8Value)
			}
		})
	}
}

func TestFloatOperands(t *testing.T) {
	values := []float64{0, math.Copysign(0, -1), 1.25, -42.5, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, value := range values {
		slot := SetOpFloat64(value)
		if slot.Int != 0 || slot.Ref != nil || slot.Cat != 2 || math.Float64bits(GetOpFloat64(slot)) != math.Float64bits(value) {
			t.Errorf("SetOpFloat64(%v) = %+v", value, slot)
		}
		if got, want := math.Float32bits(GetOpFloat32(slot)), math.Float32bits(float32(value)); got != want {
			t.Errorf("GetFloat32(%v) bits = %x, want %x", value, got, want)
		}
	}
	for _, value := range []float32{0, float32(math.Copysign(0, -1)), 0.1, -42.5, float32(math.Inf(1))} {
		slot := SetOpFloat32(value)
		if slot.Int != 0 || slot.Ref != nil || slot.Cat != 1 || math.Float64bits(slot.Flt) != math.Float64bits(float64(value)) {
			t.Errorf("SetOpFloat32(%v) = %+v", value, slot)
		}
		if got := math.Float32bits(GetOpFloat32(slot)); got != math.Float32bits(value) {
			t.Errorf("GetFloat32(SetOpFloat32(%v)) bits = %x", value, got)
		}
	}
}

func TestSetOpObj(t *testing.T) {
	for _, obj := range []*object.Object{nil, {}} {
		slot := SetOpObj(obj)
		if slot != (Operand{Ref: obj, Cat: 1}) || GetOpObj(slot) != obj {
			t.Errorf("SetOpObj(%p) = %+v; GetOpObj = %p", obj, slot, GetOpObj(slot))
		}
	}
}
