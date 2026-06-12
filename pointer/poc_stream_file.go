package pointer

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"
)

func process(chunk []byte) {
	// fmt.Print(string(chunk))
}

func PocPointerStreamFile() {
	const filename string = "./files/access.log"

	fileinfo, err := os.Stat(filename)
	if err != nil {
		log.Fatalf("Failed to stat file : %v", filename)
	}

	fmt.Printf("Processing filename : %s, size : %v mb \n", filename, (fileinfo.Size() / 1000 / 1000))

	f, err := os.Open(filename)

	if err != nil {
		log.Fatal("Failed to open file")
	}

	defer f.Close()

	data := make([]byte, 100)

	startTime := time.Now()

	fmt.Println(startTime)
	for {
		count, err := f.Read(data)
		process(data[:count])
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Fatal("Failed to read data chunk")
			} else {
				endTime := time.Now()
				fmt.Printf("End time : %v \n", endTime)
				fmt.Printf("Duration : %v \n", endTime.Sub(startTime))
				os.Exit(0)
			}
		}
	}
}
