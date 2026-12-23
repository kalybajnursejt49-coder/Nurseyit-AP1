package main

import (
	"fmt"
	"github.com/kalybajnursejt49-coder/Nurseyit-AP1/task2/inventory"
)

func main() {
	inv := make(inventory.Inventory)
	const a = "0306406152"
	const b = "123456789X"
	inventory.Add(inv, "Astana", a, 5)
	inventory.Add(inv, "Astana", b, 2)
	inventory.Add(inv, "Almaty", a, 1)
	inventory.Add(inv, "Shymkent", b, 1)
	fmt.Println(inventory.Report(inv))
	fmt.Printf("total %s: %d\n", a, inventory.Total(inv, a))
	show := func(err error) {
		if err != nil {
			fmt.Println("error:", err)
		}
	}
	show(inventory.Transfer(inv, "Astana", "Almaty", a, 2))
	show(inventory.Remove(inv, "Almaty", a, 3))
	show(inventory.Remove(inv, "Shymkent", b, 1))
	show(inventory.Remove(inv, "Aktobe", a, 1))
	show(inventory.Add(inv, "Astana", b, -2))
	show(inventory.Transfer(inv, "Astana", "Almaty", b, 5))
	show(inventory.Transfer(inv, "Astana", "Astana", b, 1))
	fmt.Println("--- after changes ---")
	fmt.Println(inventory.Report(inv))
	fmt.Printf("branches: %d | total %s: %d\n", len(inv), a, inventory.Total(inv, a))
}

