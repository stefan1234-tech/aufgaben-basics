package triangles

import "fmt"

// Erwartet eine Seitenlänge `length`.
// Zeichnet ein gleichschenkliges, rechtwinkliges Dreieck mit diesen Seitenlängen auf der Konsole.
// Das Dreieck soll komplett mit `#`-Zeichen gefüllt sein.
// Der rechte Winkel soll links unten liegen und die Seiten sollen
// vertikal bzw. horizontal verlaufen.
// Der Rand des Dreiecks soll aus `#`-Zeichen bestehen, der Innenraum soll leer sein.
func DrawEmptyTriangle(length int) {
	for i := range length {

		for j := range i {
			if j == 0 || j == i-1 {
				fmt.Print("#")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
	for range length {
		fmt.Print("#")
	}
}

// REMARKS
// - Diese Aufgabe ist eine etwas komplexere Variante der Aufgabe "Gefülltes Dreieck" bzw. "Leeres Rechteck".
//switch {
//case j == 0:
//	fmt.Print("#")
//			}
//			case j == i-1:
//				for range length {
//					fmt.Print("#")
//				}
//				fm
//			case true:
//				for k := range j {
//					if k == 0 || k == j-1 {
//						fmt.Print("#")
//					} else {
//						fmt.Print(" ")
//					}
//				}
