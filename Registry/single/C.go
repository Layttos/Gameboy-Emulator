package single

import "Gameboy-Emulator/Registry"

func GetC(gb *Registry.GameBoy) byte {
	return gb.C
}

func LoadC(gb *Registry.GameBoy, value byte) {
	gb.C = value
}

func SetC(gb *Registry.GameBoy, value byte) {
	gb.C = uint8(value & 0xFF)
}
