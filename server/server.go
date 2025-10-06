package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:3000")

	if err != nil {
		fmt.Println("Erro ao iniciar servidor.")
		return
	}
	// defer listener.Close()

	fmt.Println("Servidor escutando na porta 3000.")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Erro ao estabelecer conexão:", err)
			return
		}

		fmt.Println("Cliente conectado:", conn.RemoteAddr())

		// defer conn.Close()

		for {
			reader := bufio.NewReader(conn)
			msg, err := reader.ReadString('\n')

			if err != nil {
				continue
			}

			fmt.Printf("Mensagem recebida: %s", msg)

			trimmed := strings.TrimSpace(msg)
			grades := strings.Split(trimmed, " ")
			acc := 0.0
			failed := false

			for i := range 3 {
				grade, err := strconv.ParseFloat(grades[i], 64)

				if err != nil {
					errMsg := fmt.Sprintf("Formato de notas inválido: %s", err.Error())
					conn.Write([]byte(errMsg))
					failed = true
					break
				}

				acc += grade
			}

			if failed {
				continue
			}

			var response string
			avr := acc / 3

			if avr >= 7 {
				response = fmt.Sprintf("Aprovado com média %.2f\n", avr)
			} else {
				response = fmt.Sprintf("Reprovado com média %.2f\n", avr)
			}

			conn.Write([]byte(response))
		}
	}
}
