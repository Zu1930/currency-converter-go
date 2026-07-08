package main

import "fmt"

const (

	usdInEur = 0.88
	usdInRub = 77.90

)

func inputValue () float64 {

	var target float64

	fmt.Scan(&target)

	return  target
}

func calculation (amout float64, initial string, target string) {
}

func main(){
	inputValue ()
	
	eurInRub := usdInRub / usdInEur

	fmt.Println("EUR в RUB",eurInRub)
}