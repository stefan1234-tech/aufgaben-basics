package numbers

// Erwartet eine Zahl n und prüft, ob n eine Primzahl ist.
func IsPrime(n int) bool {
	div := 0
	for i := n; i > 0; i-- {
		if n%i == 0 {
			div = div + 1
		}
	}
	if div == 2 {
		return true
	}
	return false
}
