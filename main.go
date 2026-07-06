package main

import "fmt"

const (

	usdInEur = 0.88
	usdInRub = 77.90

)

func main(){
	
	eurInRub := usdInRub / usdInEur

	fmt.Println("EUR в RUB",eurInRub)
}