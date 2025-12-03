package main

// TODO: Написать функцию UniqueInts(input []int) []int,
// TODO: которая возвращает новый слайс без дубликатов, сохраняя порядок первых вхождений.
func UniqueInts(input []int) []int {
	check := make(map[int]struct{}, len(input))
	res := make([]int, 0, len(input))

	for _, in := range input {
		if _, ok := check[in]; ok {
			continue
		}
		check[in] = struct{}{}
		res = append(res, in)
	}
	return res
}

//Я понял по какому принципу можно быстро и почти бесплтано все проитерировать и дать результат
