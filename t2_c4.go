package main

import (
	"fmt"
	"sync"
)

// Channel
// 1.编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
// 2.实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。

func f41() {
	nums := make(chan int)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			nums <- i
			fmt.Println("发送数据=", i)
		}
		close(nums)
	}()
	go func() {
		defer wg.Done()
		for i := range nums {
			fmt.Println("接收数据=", i)
		}
	}()
	wg.Wait()
	fmt.Println("通信结束")
}

func f42() {
	// 创建缓冲大小为10的通道
	ch := make(chan int, 10)
	var wg sync.WaitGroup
	wg.Add(2)

	// 生产者协程
	go func() {
		defer wg.Done()
		for i := 1; i <= 100; i++ {
			ch <- i
			fmt.Printf("生产: %d\n", i)
		}
		close(ch)
	}()

	// 消费者协程
	go func() {
		defer wg.Done()
		for num := range ch {
			fmt.Printf("消费: %d\n", num)
		}
	}()

	wg.Wait()
	fmt.Println("通信结束")
}
