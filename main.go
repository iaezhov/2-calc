package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	OperationAVG = "AVG"
	OperationSUM = "SUM"
	OperationMED = "MED"
)

func main() {
	operation := scanOperation()
	numbers := scanNumbers()
	result := calculateOperations(operation, numbers)
	outputResult(result)
}

func scanOperation() string {
	var operation string

	for {
		fmt.Printf("Введите тип операцию (%s/%s/%s): ", OperationAVG, OperationSUM, OperationMED)
		fmt.Scan(&operation)
		if operation == OperationAVG || operation == OperationSUM || operation == OperationMED {
			break
		}
		fmt.Println("Ошибка: неизвестный тип операции. Попробуйте снова.")
	}

	return operation
}

func scanNumbers() []float64 {
	for {
		var input string
		fmt.Print("Введите числа через запятую: ")
		fmt.Scan(&input)

		numbers, err := parseFloatList(input)
		if err != nil {
			fmt.Printf("Ошибка: %s. Попробуйте снова.", err)
			continue
		}
		return numbers
	}
}

func parseFloatList(input string) ([]float64, error) {
	if input == "" {
		return []float64{}, nil
	}

	parts := strings.Split(input, ",")
	result := make([]float64, 0, len(parts))

	for i, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}

		num, err := strconv.ParseFloat(trimmed, 64)
		if err != nil {
			return nil, fmt.Errorf("ошибка в элементе %d: '%s' - %v", i, trimmed, err)
		}

		result = append(result, num)
	}

	return result, nil
}

func Sum(numbers []float64) float64 {
	sum := 0.0
	for _, num := range numbers {
		sum += num
	}
	return sum
}

func Avg(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}
	return Sum(numbers) / float64(len(numbers))
}

func Med(numbers []float64) float64 {
	if len(numbers) == 0 {
		return 0
	}

	sorted := make([]float64, len(numbers))
	copy(sorted, numbers)
	sort.Float64s(sorted)

	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2.0
}

func calculateOperations(operation string, numbers []float64) float64 {
	switch operation {
	case OperationSUM:
		return Sum(numbers)
	case OperationAVG:
		return Avg(numbers)
	case OperationMED:
		return Med(numbers)
	default:
		return 0
	}
}

func outputResult(value float64) {
	fmt.Printf("Результат: %.0f\n", value)
}
