package version

import "fmt"

const Version = "0.1.0"

func Show() {
	fmt.Println("DevSync v" + Version)
}
