package version

import "fmt"

const Version = "0.2.0"

func Show() {
	fmt.Println("DevSync v" + Version)
}
