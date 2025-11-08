package main

import (
	"fmt"
)

type User struct {
	name     string
	age      int64
	password string
}

func change(u *User) {
	u.name = "Murat"
}

/*func (u User) isElder() bool {
	a := u.age
	isTrue := false

	if a >= 18 {
		isTrue = true
	} else if a < 18 {
		isTrue = false
	}
	return isTrue
}*/
/*func (u User) getHighScore() int {
	high := 0

	for _, sc := range u.score {
		if high < sc {
			high = sc
		}
	}
	return high
}
*/
func main() {
	var user User = User{name: "Sultan", age: 16, password: "sul"}
	change(&user)
	fmt.Println(user)
}
