package main

import (
	"encoding/base64"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run tests/go_reference.go <output>")
		os.Exit(2)
	}
	output, err := os.Create(os.Args[1])
	if err != nil {
		panic(err)
	}
	for length := 0; length < 258; length++ {
		data := make([]byte, length)
		for index := range data {
			data[index] = byte((31*index + 17*length) % 256)
		}
		_, err := fmt.Fprintf(output, "%s|%s|%s|%s\n", base64.StdEncoding.EncodeToString(data),
			base64.RawStdEncoding.EncodeToString(data), base64.RawURLEncoding.EncodeToString(data), base64.URLEncoding.EncodeToString(data))
		if err != nil {
			panic(err)
		}
	}
	if err := output.Close(); err != nil {
		panic(err)
	}
}
