package main

import (
	"fmt"
)

func main() {
	var str1 string = "1. -"
	var str2 string = "2. -"
	var str3 string = "3. -"
	var str4 string = "4. -"
	var str5 string = "5. -"
	var f1 bool = false
	var f2 bool = false
	var f3 bool = false
	var f4 bool = false
	var f5 bool = false
	var num int = 0
	for {
		var name string
		fmt.Scan(&name)
		if name == "очередь" {
			fmt.Println(str1)
			fmt.Println(str2)
			fmt.Println(str3)
			fmt.Println(str4)
			fmt.Println(str5)
		} else if name == "количество" {
			fmt.Printf("Осталось свободных мест: %d\n", 5-num)
			fmt.Printf("Всего человек в очереди: %d\n", num)
		} else if name == "конец" {
			fmt.Println(str1)
			fmt.Println(str2)
			fmt.Println(str3)
			fmt.Println(str4)
			fmt.Println(str5)
			break
		} else {
			var n int
			fmt.Scan(&n)
			if n <= 0 || n >= 6 {
				fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "некорректный ввод")
			} else if num == 5 {
				fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "очередь переполнена")
			} else {
				switch n {
				case 1:
					if !f1 {
						str1 = fmt.Sprintf("1. %s", name)
						f1 = !f1
						num += 1
					} else {
						fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "место уже занято")
					}
				case 2:
					if !f2 {
						str2 = fmt.Sprintf("2. %s", name)
						f2 = !f2
						num += 1
					} else {
						fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "место уже занято")
					}
				case 3:
					if !f3 {
						str3 = fmt.Sprintf("3. %s", name)
						f3 = !f3
						num += 1
					} else {
						fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "место уже занято")
					}
				case 4:
					if !f4 {
						str4 = fmt.Sprintf("4. %s", name)
						f4 = !f4
						num += 1
					} else {
						fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "место уже занято")
					}
				case 5:
					if !f5 {
						str5 = fmt.Sprintf("5. %s", name)
						f5 = !f5
						num += 1
					} else {
						fmt.Printf("Запись на место номер %d невозможна: %s\n", n, "место уже занято")
					}
				}
			}
		}
	}
}
