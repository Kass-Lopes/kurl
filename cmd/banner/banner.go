package banner

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// cores ANSI
const (
	corVerde = "\033[32m"
	corReset = "\033[0m"
	corBold  = "\033[1m"
)

var letras = map[rune][]string{
	'K': {
		"##  ##",
		"## ## ",
		"###   ",
		"## ## ",
		"##  ##",
	},
	'U': {
		"##  ##",
		"##  ##",
		"##  ##",
		"##  ##",
		"######",
	},
	'R': {
		"##### ",
		"##  ##",
		"##### ",
		"## ## ",
		"##  ##",
	},
	'L': {
		"##    ",
		"##    ",
		"##    ",
		"##    ",
		"######",
	},
}

const alfabeto = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func charAleatorio() byte {
	return alfabeto[rand.Intn(len(alfabeto))]
}

func PrintBanner() {
	rand.Seed(time.Now().UnixNano())

	palavra := "KURL"
	altura := 5

	var linhas []string
	for i := 0; i < altura; i++ {
		var sb strings.Builder
		for _, letra := range palavra {
			padrao, ok := letras[letra]
			if !ok {
				continue
			}
			linha := padrao[i]
			var preenchido strings.Builder
			for _, c := range linha {
				if c == '#' {
					preenchido.WriteByte(charAleatorio())
				} else {
					preenchido.WriteRune(c)
				}
			}
			sb.WriteString(preenchido.String())
			sb.WriteString("        ") // espaço entre letras
		}
		linhas = append(linhas, sb.String())
	}

	fmt.Println()
	for _, l := range linhas {
		fmt.Println(corVerde + corBold + l + corReset)
	}
	fmt.Println()
	fmt.Println(corVerde + corBold + "        k u r l  —  link extractor" + corReset)
	fmt.Println(corVerde + "                by - KASS" + corReset)
	fmt.Println()
}