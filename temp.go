package main

import "fmt"

const ebulicaoK float64 = 373.2

func main() {

	var tempK float64 = ebulicaoK

	var tempC float64 = tempK - 273

	fmt.Printf("A temperatura de ebulição da água em °C é: %.2f", tempC)

}
