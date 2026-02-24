package single

import (
	"Gameboy-Emulator/Registry"
	"Gameboy-Emulator/Tools"
)

func GetA(gb *Registry.GameBoy) byte {
	return gb.A
}

func LoadA(gb *Registry.GameBoy, value byte) {
	gb.A = value
}

func AddA(gb *Registry.GameBoy, value byte) {

	sum := uint16(gb.A) + uint16(value) // calcul avant de modifier le carry flag

	if sum > 0xFF { // si somme > 255 (donc overflow)
		Registry.SetCarry(gb, true)
	} else {
		Registry.SetCarry(gb, false)
	}

	if sum == 0x0000 { // somme == 0
		Registry.SetZero(gb, true)
	} else {
		Registry.SetZero(gb, false)
	}

	Registry.SetSubtraction(gb, false)

	gb.A = uint8(sum) // on repasse en 8 bits

}

func AdcA(gb *Registry.GameBoy, value byte) {

	sum := uint16(gb.A) + uint16(value) + uint16(Tools.BoolToInt(Registry.IsCarry(gb))) // calcul avant de modifier le carry flag

	if sum > 0xFF { // si somme > 255 (donc overflow)
		Registry.SetCarry(gb, true)
	} else {
		Registry.SetCarry(gb, false)
	}

	if (gb.A&0xF)+(value&0xF)+uint8(Tools.BoolToInt(Registry.IsCarry(gb))) > 0xF {
		Registry.SetHalfCarry(gb, true)
	}

	Registry.SetSubtraction(gb, false)
	Registry.SetZero(gb, sum == 0)

	gb.A = uint8(sum) // on repasse en 8 bits

}

func SubA(gb *Registry.GameBoy, value byte) {
	a := gb.A

	res := a - value
	Registry.SetZero(gb, res == 0)

	Registry.SetSubtraction(gb, true)

	Registry.SetHalfCarry(gb, (a&0xF) < (value&0xF))

	Registry.SetCarry(gb, a < value)

	gb.A = res
}

func SubC_A(gb *Registry.GameBoy, value byte) {

	sum := uint16(gb.A) - uint16(value) - uint16(Tools.BoolToInt(Registry.IsCarry(gb)))

	if sum > 0xFF {
		Registry.SetCarry(gb, true)
	} else {
		Registry.SetCarry(gb, false)
	}

	if (gb.A&0xF)+(value&0xF)+uint8(Tools.BoolToInt(Registry.IsCarry(gb))) > 0xF {
		Registry.SetHalfCarry(gb, true)
	}
	Registry.SetSubtraction(gb, true)
	Registry.SetZero(gb, sum == 0)

	gb.A = uint8(sum)

}

func AND_A(gb *Registry.GameBoy, value byte) {
	gb.A &= value
}

func XOR_A(gb *Registry.GameBoy, value byte) {
	gb.A ^= value
}

func OR_A(gb *Registry.GameBoy, value byte) {
	gb.A |= value
}
