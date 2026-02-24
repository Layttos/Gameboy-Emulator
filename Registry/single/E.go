package single

import "Gameboy-Emulator/Registry"

func GetE(gb *Registry.GameBoy) byte {
	return gb.E
}

func LoadE(gb *Registry.GameBoy, value byte) {
	gb.E = value
}

func SetE(gb *Registry.GameBoy, value byte) {
	gb.E = uint8(value & 0xFF)
}
