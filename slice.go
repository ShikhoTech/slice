package slice

// Intersect two list
func Intersect[T comparable](a, b []T) []T {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}

	base, other := a, b
	if len(b) < len(a) {
		base, other = b, a
	}

	// Base sequence -- unique elements of the smaller slice (preserve order)
	intersection := Unique(base)
	otherSet := hashSet(other)
	writeIdx := 0
	for _, v := range intersection {
		if _, ok := otherSet[v]; ok {
			intersection[writeIdx] = v
			writeIdx++
		}
	}

	intersection = intersection[:writeIdx]
	if len(intersection) == 0 {
		return nil
	}

	return intersection
}

// Unique returns a slice with unique elements
func Unique[V comparable](slice []V) []V {
	if len(slice) == 0 {
		return nil
	}

	hashSet := make(map[V]struct{}, len(slice))
	result := make([]V, 0, len(slice))
	for _, elem := range slice {
		if _, ok := hashSet[elem]; !ok {
			result = append(result, elem)
			hashSet[elem] = struct{}{}
		}
	}

	return result
}

func hashSet[V comparable](slice []V) map[V]struct{} {
	if len(slice) == 0 {
		return nil
	}

	result := make(map[V]struct{}, len(slice))
	for _, elem := range slice {
		result[elem] = struct{}{}
	}

	return result
}
