package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Atividade 1 

func atividade1() {
	fmt.Println("Atividade 1")
	fmt.Println("Três Goroutines se comunicando via channels")
	fmt.Println("===========================================")

	ch := make(chan int, 5)
	var wg sync.WaitGroup

	// Producer 1
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			ch <- i * 10
		}
		fmt.Println("Producer 1 terminou")
	}()

	// Producer 2
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			ch <- i * 100
		}
		fmt.Println("Producer 2 terminou")
	}()

	// Consumer
	wg.Add(1)
	go func() {
		defer wg.Done()
		count := 0
		for num := range ch {
			count++
			fmt.Printf("Consumer recebeu: %d (total: %d)\n", num, count)
		}
		fmt.Println("Consumer terminou")
	}()

	// Fecha o canal 
	go func() {
		wg.Wait()
		close(ch)
	}()

	// saída
	time.Sleep(2 * time.Second)
	fmt.Println("Atividade 1 concluída!")
}

// Atividade 2

func atividade2() {
	fmt.Println("Atividade 2")
	fmt.Println("Simulação de Sensores com Select")
	fmt.Println("================================")

	ch := make(chan string, 3)
	var wg sync.WaitGroup

	// Sensor de Temperatura
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			time.Sleep(300 * time.Millisecond)
			temp := fmt.Sprintf("%.1f°C", 15.0+rand.Float64()*25.0)
			ch <- fmt.Sprintf("Temperatura: %s", temp)
		}
	}()

	// Sensor de Pressão
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			time.Sleep(500 * time.Millisecond)
			pressao := fmt.Sprintf("%.1f hPa", 980.0+rand.Float64()*40.0)
			ch <- fmt.Sprintf("Pressão: %s", pressao)
		}
	}()

	// Sensor de Umidade
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; i <= 5; i++ {
			time.Sleep(400 * time.Millisecond)
			umidade := fmt.Sprintf("%.1f%%", 30.0+rand.Float64()*70.0)
			ch <- fmt.Sprintf("Umidade: %s", umidade)
		}
	}()

	// Fecha o canal
	go func() {
		wg.Wait()
		close(ch)
		fmt.Println("Todos os sensores terminaram")
	}()

	// Processa leituras com select
	leituras := 0
	for {
		select {
		case mensagem, ok := <-ch:
			if !ok {
				fmt.Printf("Total de leituras: %d\n", leituras)
				fmt.Println("Atividade 2 concluída!")
				return
			}
			leituras++
			fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05.000"), mensagem)
		}
	}
}



// ========== MENU PRINCIPAL ==========

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("Goroutines")
	fmt.Println("=================================")

	for {
		fmt.Println("\nEscolha uma atividade:")
		fmt.Println("1 - Producers e Consumer")
		fmt.Println("2 - Sensores com Select")
		fmt.Println("0 - Sair")
		fmt.Print("Opção: ")

		var opcao int
		fmt.Scanln(&opcao)

		switch opcao {
		case 1:
			atividade1()
		case 2:
			atividade2()
		case 0:
			fmt.Println("Saindo...")
			return
		default:
			fmt.Println("Opção inválida! Tente novamente.")
		}

		time.Sleep(1 * time.Second)
	}
}