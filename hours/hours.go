package main

import (
	"errors"
	"strings"
	"unicode/utf8"
    "time"
)

func currentDayOfTheWeek() string {
	week := time.Now().Weekday().String()
	switch week{
	case "Sunday":
		return "Воскресенье"
	case "Monday":
		return "Понедельник"
	case "Tuesday":
		return "Вторник"
	case "Wednesday":
		return "Среда"
	case "Thursday":
		return "Четверг"
	case "Friday":
		return "Пятница"
	case "Saturday":
		return "Суббота"
	}
	return ""
}

func dayOrNight() string{
	if time.Now().Hour() >= 10 && time.Now().Hour() <= 22{
		return "День"
	}
	return "Ночь"
}

func nextFriday() int{
	str := currentDayOfTheWeek();
	switch str{
	case "Воскресенье":
		return 5 
	case "Понедельник":
		return 4
	case "Вторник":
		return 3
	case "Среда":
		return 2
	case "Четверг":
		return 1
	case "Пятница":
		return 0
	case "Суббота":
		return 6
	}
	return 0
}

func CheckCurrentDayOfTheWeek(answer string) bool{
	str := currentDayOfTheWeek()
	if strings.ToLower(str) == strings.ToLower(answer){
		return true
	}
	return false
}

func CheckNowDayOrNight(answer string) (bool, error){
	if utf8.RuneCountInString(answer) != 4{
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}
	str := dayOrNight()
	if strings.ToLower(str) == strings.ToLower(answer){
		return true, nil
	}
	return false, nil
}