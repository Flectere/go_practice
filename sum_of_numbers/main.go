package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введите числа через пробел: ")
	scanner.Scan()
	nums := strings.Fields(scanner.Text())
	sum := 0
	for _, s := range nums {
		number, _ := strconv.Atoi(s)
		sum += number
	}
	fmt.Println("Сумма:", sum)
}
