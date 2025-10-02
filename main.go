package main

import (
	"bufio"
	"fmt"
	"net"
)

const port = "8080"

func main() {
	ls, err := net.Listen("tcp", fmt.Sprint(":"+port))
	if err != nil {
		panic(err)
	}

	defer ls.Close()

	for {
		con, err := ls.Accept()
		fmt.Println("Conexão estabelecida")
		if err != nil {
			panic(err)
		}

		go handleCon(con)
	}
}

func handleCon(con net.Conn) {
	data, _ := bufio.NewReader(con).ReadString('\n')
	fmt.Println("Dado recebido:", data)
	con.Write([]byte("Sua mensagem foi recebida com sucesso!"))
	con.Close()
}
