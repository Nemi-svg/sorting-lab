package main

import "fmt"

type Queue []int

func (q *Queue) Enqueue(v int) {
	*q = append(*q, v)
}

func (q *Queue) Dequeue() int {
	if len(*q) == 0 {
		return -1
	}
	val := (*q)[0]
	*q = (*q)[1:]
	return val
}

func main() {
	queue := Queue{}
	queue.Enqueue(10)
	queue.Enqueue(20)
	queue.Enqueue(30)

	fmt.Println("Очередь:", queue)
	fmt.Println("Извлекли:", queue.Dequeue())
	fmt.Println("Очередь теперь:", queue)
}
