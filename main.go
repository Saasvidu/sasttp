package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal("Error opening file:", err)
	}
	
	str := ""
	for {
		data := make([]byte, 8)
		n, err := file.Read(data)
		
		if err == io.EOF{
			break
		} else if err != nil {
			log.Fatal("Error reading file:", err)
		}
		
		data = data[:n]
		i := bytes.IndexByte(data, '\n')
		if i != -1 {
			str += string(data[:i])
			data = data[i+1:]
			fmt.Printf("Read: %s\n", str)
			str = ""
		}

		str += string(data)
	}
}