package main

import "fmt"

type Node struct {
	val  int
	next *Node
}

func main() {

	head := &Node{val: 1}
	head.next = &Node{val: 2}
	head.next.next = &Node{val: 3}

	fmt.Print("Список: ")
	for curr := head; curr != nil; curr = curr.next {
		fmt.Printf("%d ", curr.val)
	}
	fmt.Println()

	newHead := &Node{val: 0, next: head}
	head = newHead

	fmt.Print("После добавления 0 в начало: ")
	for curr := head; curr != nil; curr = curr.next {
		fmt.Printf("%d ", curr.val)
	}
	fmt.Println()
}
