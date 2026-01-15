/** Программа выводит на экран числа от 1 до 100.
 * При этом вместо чисел, кратных трём, программа должна выводить слово Fizz, а вместо кратных пяти — Buzz.
 * Если число кратно и трём, и пяти, программа должна выводить слово FizzBuzz.
 */

package main

import "fmt"

func main() {
	for i := 1; i <= 100; i++ {
		found := false

		// Если кратно 3, то выводим Fizz
		if i%3 == 0 {
			fmt.Printf("Fizz")
			found = true
		}
		// Если кратно 5, выводим Buzz
		if i%5 == 0 {
			fmt.Printf("Buzz")
			found = true
		}
		// Если кратно 3 и 5, выводим FizzBuzz

		if !found {
			// Если не выполнилось ни одно из условий, то выводим число
			fmt.Println(i)
			continue
		}

		fmt.Println()
	}
}
