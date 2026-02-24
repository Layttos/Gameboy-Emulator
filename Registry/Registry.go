package Registry

type GameBoy struct {
	A    byte // Accumulateur
	F    byte // Flags
	B, C byte
	D, E byte
	H, L byte

	SP uint16 // Stack Pointer
	PC uint16 // Program Pointer

	Memory [65536]byte

	IME bool // Interrupt Master
	IE  byte // Interrupt Enable
	IF  byte // Interrupt Flag

}

/*

Nota Bene pour moi-même :

1000 0000 <=> Flag Z == 1
0100 0000 <=> Flag N == 1 /!\ C'est pas pour vérifier la négativité mais si on fait une soustraction
0010 0000 <=> Flag H == 1 --> Half Carry
0001 0000 <=> Flag C == 1 --> Carry

*/

/* Zero flag */

func IsZero(gb *GameBoy) bool {
	return (gb.F >> 7) == 1
}

func SetZero(gb *GameBoy, value bool) {
	if value {
		gb.F |= 1 << 7
	} else {
		gb.F &^= 1 << 7
	}
}

/* Subtraction flag */

func IsSubtraction(gb *GameBoy) bool {
	return ((gb.F >> 6) & 1) == 1
}

func SetSubtraction(gb *GameBoy, value bool) {
	if value {
		gb.F |= 1 << 6
	} else {
		gb.F &^= 1 << 6
	}
}

/* Half Carry flag */

func IsHalfCarry(gb *GameBoy) bool {
	return ((gb.F >> 5) & 1) == 1
}

func SetHalfCarry(gb *GameBoy, value bool) {
	if value {
		gb.F |= 1 << 5
	} else {
		gb.F &^= 1 << 5
	}
}

/* Carry flag */

func IsCarry(gb *GameBoy) bool {
	return ((gb.F >> 4) & 1) == 1
}

func SetCarry(gb *GameBoy, value bool) {
	if value {
		gb.F |= 1 << 4
	} else {
		gb.F &^= 1 << 4
	}
}
