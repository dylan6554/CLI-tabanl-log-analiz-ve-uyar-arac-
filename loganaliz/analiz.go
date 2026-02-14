package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
)

func kontrol(line string, kelimeler []string) bool {
	for _, kelime := range kelimeler {
		if strings.Contains(line, kelime) {
			return true
		}
	}
	return false
}

func encok(sayac map[string]int) (string, int) {
	encokıp := ""
	encokdeger := 0

	for ip, adet := range sayac {
		if adet > encokdeger {
			encokdeger = adet
			encokıp = ip
		}
	}
	return encokıp, encokdeger
}

var (
	ipRegex   = regexp.MustCompile(`\b\d{1,3}(\.\d{1,3}){3}\b`)
	basarisiz = []string{"Failed password", "authentication failure", "invalid user"}
	basarili  = []string{"Accepted password", "session opened"}
	http      = []string{"GET", "POST", "PUT", "DELETE"}
)

func analiz() {
	file, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer file.Close()

	ipsayaci := make(map[string]int)
	httpsayaci := make(map[string]int)
	basarilisayac := 0
	basarisizsayac := 0

	tarama := bufio.NewScanner(file)
	for tarama.Scan() {
		line := tarama.Text()
		ip := ipRegex.FindString(line)
		ip2 := net.ParseIP(ip)
		if ip2 != nil {
			ipsayaci[ip2.String()]++
		}

		if kontrol(line, basarisiz) {
			basarisizsayac++
		}

		if kontrol(line, basarili) {
			basarilisayac++
		}

		if kontrol(line, http) {
			httpsayaci[ip2.String()]++
		}
	}

	fmt.Printf("Log Özeti\n")

	if basarilisayac > 0 || basarisizsayac > 0 {
		fmt.Printf("Başarılı giriş sayısı: %d\n", basarilisayac)
		fmt.Printf("Başarısız giriş sayısı: %d\n", basarisizsayac)
	}

	encokıp, encokdeger := encok(ipsayaci)
	if encokdeger > 0 {
		fmt.Printf("En çok deneme yapan IP: %s deneme sayısı : %d\n", encokıp, encokdeger)
	}

	http, httpsayaci2 := encok(httpsayaci)
	if httpsayaci2 > 0 {
		fmt.Printf("En çok HTTP isteği atan IP: %s istek sayısı : %d\n", http, httpsayaci2)
	}

}
