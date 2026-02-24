package single

import (
	"Gameboy-Emulator/Registry"
)

func GetB(gb *Registry.GameBoy) byte {
	return gb.B
}

func GetBC(gb *Registry.GameBoy) uint16 {
	return (uint16(gb.B) << 8) | uint16(gb.C)
}

func LoadB(gb *Registry.GameBoy, value byte) {
	gb.B = value
}

func LoadBC(gb *Registry.GameBoy, value uint16) {
	gb.C = uint8(value & 0xFF)
	gb.B = uint8(value >> 8)
}

func SetB(gb *Registry.GameBoy, value byte) {
	gb.B = uint8(value & 0xFF)
}

func SetBC(gb *Registry.GameBoy, value uint16) {
	gb.C = uint8(value & 0xFF)
	gb.B = uint8((value >> 8) & 0xFF)
}

func INC_B(gb *Registry.GameBoy) {
	SetB(gb, GetB(gb)+0x0001)
}

func INC_BC(gb *Registry.GameBoy) {
	SetBC(gb, GetBC(gb)+0x0001)
}

func DEC_BC(gb *Registry.GameBoy) {
	SetBC(gb, GetBC(gb)-0x0001)
}

func DEC_B(gb *Registry.GameBoy) {
	SetB(gb, GetB(gb)-0x0001)
}
