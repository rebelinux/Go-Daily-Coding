package main

import "fmt"

func main() {

	userAccess := map[string]bool{
		"john":  true,
		"jesus": false,
		"jane":  true,
	}

	var name string

	fmt.Print("Username:")

	fmt.Scan(&name)

	fmt.Println(name)

	if hasAccess, ok := userAccess[name]; ok && hasAccess {
		fmt.Println("John has access to the system")
	} else {
		fmt.Println("access not granted")
	}

}
