package frames

import (
	"bakeoff/slotty/object"
)

type Operand struct {
	Int int64          // booleans, integers (8-, 16-, 32-, and 64-bits)
	Flt float64        // Java float and double
	Ref *object.Object // object pointers
	Cat byte           // JVM primitive category: 1 or 2
}

func NewOpInt(arg int64, cat byte) Operand { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: cat} }
func NewOpFloat64(arg float64) Operand     { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: 0x02} }
func NewOpFloat32(arg float32) Operand {
	return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: 0x01}
}
func NewOpObj(obj *object.Object) Operand   { return Operand{Int: 0, Flt: 0, Ref: obj, Cat: 0x01} }
func GetInt64(slot Operand) int64           { return slot.Int }
func GetInt32(slot Operand) int32           { return int32(slot.Int) }
func GetInt16(slot Operand) int16           { return int16(slot.Int) }
func GetInt8(slot Operand) int8             { return int8(slot.Int) }
func GetFloat64(slot Operand) float64       { return slot.Flt }
func GetFloat32(slot Operand) float32       { return float32(slot.Flt) }
func GetObject(slot Operand) *object.Object { return slot.Ref }
