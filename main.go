package main

import (
	"fmt"
)

func main() {

	fmt.Println(first("hELLO"))          //  first letter
	fmt.Println(string("hello"[2]))      // to print first letter
	fmt.Println("hello" + " " + "world") // hello and world together

}

// 1
func first(s string) string {

	return string(s[2])
}

// to count  number of characters in a string


/*

package main

import "fmt"

func main() {
	s := "hello"
	fmt.Println(len(s))
}


// to count words in a sentence

import "strings"

count := len(strings.Fields("hello world go"))


// first letter of a string
fmt.Println(string("hello"[0]))


last letter of a string

s := "hello"
fmt.Println(string(s[len(s)-1]))


//remove all spaces

import "strings"

fmt.Println(strings.ReplaceAll("hello world", " ", ""))





/*


// if a string contains a sub string
/*



package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("hello world", "world"))
}

// to remove spaces from a world

package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "hello world"
	fmt.Println(strings.ReplaceAll(s, " ", ""))
}


to count nunber of vowels

func countVowels(s string) int {
	count := 0
	for _, c := range s {
		if c=='a'||c=='e'||c=='i'||c=='o'||c=='u'{
			count++
		}
	}
	return count
}


// palindrome

func isPalindrome(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}

// to convert "10" to 10

package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(stringToInt("10"))
}

func stringToInt(s string) (int, error) {
	n, err := strconv.Atoi(s)
	return n, err
}

to convert from 10 to "10"

package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(intToString(10))
}

func intToString(n int) string {
	return strconv.Itoa(n)
}


package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(hexToDecimal(10))
}

func hexToDecimal(s int) (string, error) {
	return strconv.Itoa(s), nil





*/


