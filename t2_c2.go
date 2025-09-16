package main

import (
	"fmt"
	"sync"
	"time"
)

// Goroutine
// 2.1 编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数
// 2.2 设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间

func f21() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i += 2 {
			fmt.Println("从1到10的奇数=", i)
		}
	}()

	go func() {
		defer wg.Done()
		for i := 2; i <= 10; i += 2 {
			fmt.Println("从2到10的偶数=", i)
		}
	}()
	wg.Wait()
	fmt.Println("打印完成")

}

type Task func()
type TaskResult struct {
	ID       int
	Duration time.Duration
}

func f22(tasks []Task) []TaskResult {
	var wg sync.WaitGroup
	results := make(chan TaskResult, len(tasks))
	for i, task := range tasks {
		wg.Add(1)
		go func(id int, task Task, wg *sync.WaitGroup, results chan<- TaskResult) {
			defer wg.Done()
			start := time.Now()
			task()
			duration := time.Since(start)
			results <- TaskResult{
				ID:       id,
				Duration: duration,
			}
		}(i, task, &wg, results)
	}
	wg.Wait()
	close(results)
	// 读取管道内的执行结果
	var taskResults []TaskResult
	for result := range results {
		taskResults = append(taskResults, result)
	}
	return taskResults
}
