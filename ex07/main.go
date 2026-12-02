package main

import "fmt"

func main() {
	// TODO: create a map called "modules"

	modules := make(map[int]string)

	fmt.Println("Modul 104:", modules[104])
	fmt.Println("Modul 117:", modules[117])
	fmt.Println("Modul 346:", modules[346])

	delete(modules, 104)
	modules[007] = "Modul 007:"
	modules[104] = "Modul 020:"
	fmt.Println(modules)
}
