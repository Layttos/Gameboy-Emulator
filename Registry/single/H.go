package single

import "Gameboy-Emulator/Registry"

func GetH(gb *Registry.GameBoy) byte {
	return gb.H
}

func LoadH(gb *Registry.GameBoy, value byte) {
	gb.H = value
}

func SetHL(gb *Registry.GameBoy, value uint16) {
	gb.L = uint8(value & 0xFF)
	gb.H = uint8((value >> 8) & 0xFF)
}

func SetH(gb *Registry.GameBoy, value byte) {
	gb.H = uint8(value & 0xFF)
}

func INC_HL(gb *Registry.GameBoy) {
	SetBC(gb, GetBC(gb)+0x0001)
}

func DEC_HL(gb *Registry.GameBoy) {
	SetBC(gb, GetBC(gb)-0x0001)
}
