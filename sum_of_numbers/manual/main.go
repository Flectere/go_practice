package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	var input string
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Введите числа через пробел: ")
	scanner.Scan()
	input = scanner.Text()

	nums := []int{}
	var number []byte
	for i := 0; i < len(input); i++ {
		if input[i] != ' ' {
			number = append(number, input[i])
			continue
		}
		digit, _ := strconv.Atoi(string(number))
		nums = append(nums, digit)
		number = []byte{}
	}
	digit, _ := strconv.Atoi(string(number))
	nums = append(nums, digit)
	sum := 0
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}
	fmt.Println("Сумма:", sum)
}
