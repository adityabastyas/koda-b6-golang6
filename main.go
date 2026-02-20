package main

import (
	"fmt"
	"time"
)

type Person struct {
	Name string
	Wait int
}

func main() {

	data := []Person{
		{
			Name: "Adit",
			Wait: 3,
		},
		{
			Name: "Anton",
			Wait: 5,
		},
		{
			Name: "Aska",
			Wait: 2,
		},
		{
			Name: "Jaka",
			Wait: 5,
		},
		{
			Name: "reza",
			Wait: 6,
		},
		{
			Name: "arif",
			Wait: 7,
		},
		{
			Name: "vincent",
			Wait: 4,
		},
		{
			Name: "hilal",
			Wait: 8,
		},
		{
			Name: "wildan",
			Wait: 9,
		},
		{
			Name: "ghifar",
			Wait: 3,
		},
		{
			Name: "hilmy",
			Wait: 9,
		},
		{
			Name: "virgil",
			Wait: 4,
		},
		{
			Name: "mas irul",
			Wait: 1,
		},
		{
			Name: "",
			Wait: 2,
		},
	}

	ch := make(chan Person)

	go func() {
		for x := range ch {
			if x.Name == "" {
				fmt.Println("Nama tidak boleh kosong")
				return
			}

			fmt.Println("Memulai antrian...")

			time.Sleep(time.Duration(x.Wait) * time.Second)

			fmt.Printf("Pesanan %s sudah siap\n", x.Name)

		}

	}()

	for _, p := range data {
		ch <- p
	}

}
