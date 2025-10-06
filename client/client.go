package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:3000")
	if err != nil {
		fmt.Println("Erro ao estabelecer conexão ao servidor.")
		return
	}
	// defer conn.Close()

	fmt.Println("Conectado ao servidor.")
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("Digite suas três notas [ou 'quit' para sair]:\n> ")
		text, _ := reader.ReadString('\n')

		if strings.Contains(text, "quit") {
			fmt.Print("Conexão encerrada.")
			conn.Close()
			break
		}

		conn.Write([]byte(text))

		message, _ := bufio.NewReader(conn).ReadString('\n')
		fmt.Print("Resposta do servidor: " + message + "\n")
	}
}
