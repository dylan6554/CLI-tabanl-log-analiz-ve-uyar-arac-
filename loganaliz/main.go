package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Kullanım log dosyası analizi ise :  docker run 1 <logdosyasıyolu> \n anlık izleme ise : docker run loganaliz 2 <logdosyasıyolu> <kuraldosyası> <csvdosyası>")

	secim := os.Args[1]

	switch secim {
	case "1":
		analiz()
	case "2":
		izleme()

	default:
		fmt.Println("Geçersiz seçim")
	}
}
