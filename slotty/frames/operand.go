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

// Set Operand struct.
func SetOpInt64(arg int64, cat byte) Operand { return Operand{Int: arg, Flt: 0, Ref: nil, Cat: cat} }
func SetOpInt32(arg int32, cat byte) Operand {
	return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: cat}
}
func SetOpInt16(arg int16, cat byte) Operand {
	return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: cat}
}
func SetOpInt8(arg int8, cat byte) Operand {
	return Operand{Int: int64(arg), Flt: 0, Ref: nil, Cat: cat}
}
func SetOpFloat64(arg float64) Operand { return Operand{Int: 0, Flt: arg, Ref: nil, Cat: 0x02} }
func SetOpFloat32(arg float32) Operand {
	return Operand{Int: 0, Flt: float64(arg), Ref: nil, Cat: 0x01}
}
func SetOpObj(obj *object.Object) Operand { return Operand{Int: 0, Flt: 0, Ref: obj, Cat: 0x01} }

// Get value from Operand struct.
func GetOpInt64(slot Operand) int64        { return slot.Int }
func GetOpInt32(slot Operand) int32        { return int32(slot.Int) }
func GetOpInt16(slot Operand) int16        { return int16(slot.Int) }
func GetOpInt8(slot Operand) int8          { return int8(slot.Int) }
func GetOpFloat64(slot Operand) float64    { return slot.Flt }
func GetOpFloat32(slot Operand) float32    { return float32(slot.Flt) }
func GetOpObj(slot Operand) *object.Object { return slot.Ref }
