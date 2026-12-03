package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите целые числа через пробел: ")
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(line)

	parts := strings.Fields(line)
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			fmt.Printf("Пропущено нечисловое значение: %s\n", p)
			continue
		}
		nums = append(nums, n)
	}

	fmt.Print("В обратном порядке: ")
	for i := len(nums) - 1; i >= 0; i-- {
		fmt.Printf("%d ", nums[i])
	}
	fmt.Println()
}
