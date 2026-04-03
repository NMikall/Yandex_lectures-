package main

import (
	"fmt"
	"strings"
)


func AnalyzeText(text string){
	mas := strings.FieldsFunc(text, func(r rune) bool {
        return r == ' ' || r == '.' || r == ',' || r == '?' || r == '!'
    })
	fmt.Printf("Количество слов: %d\n", len(mas))
	m := make(map[string]int)
	for _, k := range mas{
		m[strings.ToLower(k)]++
	}
	maxi := 0
	str := ""
	for i, k := range m{
		if k > maxi{
			str = i
			maxi = k
		}
	}
	fmt.Printf("Количество уникальных слов: %d\n", len(m))
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", str, maxi)
	mCopy := make(map[string]int)
	for k, v := range m {
		mCopy[k] = v
	}
	sr := getTopWords(mCopy, 5)
	fmt.Printf("Топ-5 самых часто встречающихся слов:\n")
	for i := range 5{
		fmt.Printf("\"%s\": %d раз\n", sr[i], m[sr[i]])
	}
}

func getTopWords(wordMap map[string]int, n int) []string{
	st := make([]string, 0, n)
	for n > 0{
		maxi := 0
		str := " "
		for i, k := range wordMap{
			if k > maxi{
				str = i
				maxi = k
			}
		}
		st = append(st, str)
		delete(wordMap, str)
        n--
	}
	return st
}