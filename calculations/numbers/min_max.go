package numbers

// Berechnet das Minimum von zwei Zahlen.
func Min(a, b int) int {
	switch {
	case a == b:
		return a
	case a > b:
		return b
	case a < b:
		return a
	}
	return 0
}

// Berechnet das Maximum von zwei Zahlen.
func Max(a, b int) int {
	switch {
	case a == b:
		return a
	case a > b:
		return a
	case a < b:
		return b
	}
	return 0
}
