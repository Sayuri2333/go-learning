package main

import (
	"fmt"
	tempconv "gopl.io/ch2/tempconv"
)

func main() {
  fmt.Println(tempconv.AbsoluteZeroC)
  fmt.Println(tempconv.FreezingC)
  fmt.Printf("Brrrr! %v\n", tempconv.AbsoluteZeroC) 
  fmt.Println(tempconv.CToF(tempconv.BoilingC))
}