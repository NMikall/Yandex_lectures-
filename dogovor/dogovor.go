package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var firstName string
	var secondName string
	var otch string
	var timeNow string
	var a float64
	var b float64
	var c float64
	fmt.Scanln(&timeNow)
	fmt.Scanln(&firstName)
	fmt.Scanln(&secondName)
	fmt.Scanln(&otch)
	fmt.Scanln(&a)
	fmt.Scanln(&b)
	fmt.Scanln(&c)

	timeNew, _ := time.Parse("02.01.2006", timeNow)
	date := timeNew.AddDate(0, 0, 15)
	total := a + b + c
	var rub int = int(total)
	var kop int = int(math.Round(total*100)) % 100
	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\nДата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\nОбщая сумма выплат составит %d руб. %d коп.\n\nС уважением,\nГл. бух. Иванов А.Е.", secondName, firstName, otch, date.Format("02.01.2006"), rub, kop)
}
