package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

func GetNumType(nums ...interface{}) map[string]string {
	names := []string{"numDecimal", "numOctal", "numHexadecimal", "pi", "name", "isActive", "complexNum"}
	types := make(map[string]string)
	for i, v := range nums {
		if i < len(names) {
			types[names[i]] = reflect.TypeOf(v).String()
		}
	}

	return types
}

func AllToString(numDecimal, numOctal, numHexadecimal int, pi float64, name string, isActive bool, complexNum complex64) []string {
	return []string{
		strconv.Itoa(numDecimal),
		strconv.Itoa(numOctal),
		strconv.Itoa(numHexadecimal),
		strconv.FormatFloat(pi, 'f', -1, 64),
		name,
		strconv.FormatBool(isActive),
		fmt.Sprintf("%v", complexNum),
	}
}

func JoinStrings(slice []string) string {
	return strings.Join(slice, "")
}

func StringToRune(str string) []rune {
	return []rune(str)
}

func AddSalt(r []rune, salt string) []rune {
	middle := len(r) / 2
	runeSalt := []rune(salt)

	res := make([]rune, 0, len(r)+len(runeSalt))
	res = append(res, r[:middle]...)
	res = append(res, runeSalt...)
	res = append(res, r[middle:]...)
	return res
}

func HashRunes(addedSalt []rune) string {
	s := string(addedSalt)
	hash := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", hash)
}

func printHeader(title string) {
	fmt.Printf("\n%s\n", title)
	fmt.Println(strings.Repeat("-", len(title)))
}
func main() {
	var numDecimal int = 42           // Десятичная система
	var numOctal int = 052            // Восьмеричная система
	var numHexadecimal int = 0x2A     // Шестнадцатиричная система
	var pi float64 = 3.14             // Тип float64
	var name string = "Golang"        // Тип string
	var isActive bool = true          // Тип bool
	var complexNum complex64 = 1 + 2i // Тип complex64

	printHeader("Nums Type")
	types := GetNumType(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	varNames := []string{"numDecimal", "numOctal", "numHexadecimal", "pi", "name", "isActive", "complexNum"}
	for _, varName := range varNames {
		if typeStr, ok := types[varName]; ok {
			fmt.Printf("%s: %s\n", varName, typeStr)
		}
	}

	printHeader("Converted Strings")
	stringSlice := AllToString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	for i, s := range stringSlice {
		fmt.Printf("%s: \"%s\"\n", varNames[i], s)
	}

	printHeader("One Big String")
	str := JoinStrings(stringSlice)
	fmt.Println(str)

	printHeader("Rune Slice")
	r := StringToRune(str)
	fmt.Println(r)

	printHeader("Added Salt")
	salt := "go-2024"
	addedSalt := AddSalt(r, salt)
	fmt.Println(addedSalt)

	printHeader("Hashed Result")
	h := HashRunes(addedSalt)
	fmt.Printf("SHA256: %s\n", h)
}
