package single

import "Gameboy-Emulator/Registry"

func GetD(gb *Registry.GameBoy) byte {
	return gb.D
}

func getDE(gb *Registry.GameBoy) uint16 {
	return (uint16(gb.C) << 8) | uint16(gb.B)
}

func LoadD(gb *Registry.GameBoy, value byte) {
	gb.D = value
}

func LoadDE(gb *Registry.GameBoy, value uint16) {
	gb.E = uint8(value & 0xFF)
	gb.D = uint8(value >> 8)
}

func SetD(gb *Registry.GameBoy, value byte) {
	gb.D = uint8(value & 0xFF)
}

func SetDE(gb *Registry.GameBoy, value uint16) {
	gb.D = uint8(value & 0xFF)
	gb.E = uint8((value >> 8) & 0xFF)
}
