package main

import (
	"bytes"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)

	go func() {
		defer f.Close()
		defer close(out)

		str := ""
		for {
			data := make([]byte, 8)
			n1, err := f.Read(data)

			if err != nil {
				break
			}

			// fmt.Print("read:", string(data[:n1]), "\n")
			data = data[:n1]

			if i := bytes.IndexByte(data, '\n'); i != -1 {
				str += string(data[:i])
				data = data[i+1:]
				// fmt.Printf("read %s\n", str)
				out <- str
				str = ""
			}
			str += string(data)
		}

		if len(str) != 0 {
			out <- str
		}
	}()

	return out
}

func main() {

	listener, err := net.Listen("tcp", ":42069")

	if err != nil {
		log.Fatal("error, ", err)
	}

	for {
		conn, err := listener.Accept()

		if err != nil {
			log.Fatal("error, ", err)
		}

		for line := range getLinesChannel(conn) {
			log.Println(line)
		}
	}
}
