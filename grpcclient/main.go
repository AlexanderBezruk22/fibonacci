package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	fibonacci "fibonacci/proto/codegen/github.com/AlexanderBezruk22/fibonacci/proto/codegen"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	serverAddr = "localhost:50051"
)

func main() {
	conn, err := grpc.Dial(
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("Не удалось подключиться к серверу: %v", err)
	}
	defer conn.Close()

	client := fibonacci.NewFibonacciServiceClient(conn)

	indexToCalculate := uint32(30)

	fmt.Printf("--- 1. Вызов Unary метода Calculate (Индекс: %d) ---\n", indexToCalculate)
	callCalculate(client, indexToCalculate)

	fmt.Printf("\n--- 2. Вызов Server Streaming метода GenerateSequence (Индекс: %d) ---\n", indexToCalculate)
	callGenerateSequence(client, indexToCalculate)
}

func callCalculate(client fibonacci.FibonacciServiceClient, n uint32) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	request := &fibonacci.FibonacciRequest{
		N: n,
	}

	response, err := client.Calculate(ctx, request)
	if err != nil {
		log.Printf("Ошибка при вызове Calculate: %v", err)
		return
	}

	fmt.Printf("Получен результат для F(%d): %s\n", n, response.GetResult())
}

func callGenerateSequence(client fibonacci.FibonacciServiceClient, n uint32) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	request := &fibonacci.FibonacciRequest{
		N: n,
	}

	stream, err := client.GenerateSequence(ctx, request)
	if err != nil {
		log.Fatalf("Ошибка при вызове GenerateSequence: %v", err)
	}

	fmt.Println("Индекс | Значение")
	fmt.Println("-------|----------")

	for {
		value, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("Ошибка при чтении из потока: %v", err)
		}

		fmt.Printf("%5d | %s\n", value.GetIndex(), value.GetValue())
	}
}
