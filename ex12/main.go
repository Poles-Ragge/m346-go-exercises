package main

import "fmt"

type FullName struct {
	Firstname string
	Lastname  string
}

type BirthDay struct {
	BirthDay   byte
	BirthMonth byte
	BirthYear  uint16
}

type Profile struct {
	FullName
	BirthDay
	NumberOfSiblings byte
	ZodiacSign       rune
}

func main() {
	var me = Profile{
		FullName: FullName{
			Firstname: "Luka",
			Lastname:  "Vucer",
		},
		BirthDay: BirthDay{
			13,
			12,
			2007,
		},
		NumberOfSiblings: 0,
		ZodiacSign:       '\u2650',
	}
	fmt.Println(me)

	fmt.Println("Siblings Before:", me.NumberOfSiblings)
	me.NumberOfSiblings++
	fmt.Println("Siblings After:", me.NumberOfSiblings)
}
