package slices

func SumS(numbers []int) (sum int) {
	for _, number := range numbers {
		sum += number
	}
	return
}

func SumAll(slice ...[]int) []int {
	var results []int
	for _, numbers := range slice {
		results = append(results, SumS(numbers))
	}
	return results
}

func SumAllTails(slices ...[]int) (results []int) {
	for _, numbers := range slices {
		if len(numbers) == 0 {
			results = append(results, 0)
		} else {
			results = append(results, SumS(numbers[1:]))
		}
	}
	return results
}
