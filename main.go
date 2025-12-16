package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	links := []string{

		"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRGGlF2Gnjg0DFcnzD7Xj0Li6766O9XFg__Tw&s",
		"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTRwBp-me2dyzgcBm-gfJytWWKbbDbWyC6a3Q&s",
		"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRKClbPcuTcrA2rezeZlw8hLtu_metxHU9I6g&s",
		"https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSc2fbuh_C4eaEMuKIaLVkGT4ckqfuYYDeklg&s",
	}

	for i := 0; i < 4; i++ {
		link := links[i]

		filename := fmt.Sprintf("image%d.jpg", i+1)

		resp, _ := http.Get(link)
		file, _ := os.Create(filename)

		io.Copy(file, resp.Body)

		file.Close()
		resp.Body.Close()

		fmt.Println(" downloaded:", filename)
	}
}
