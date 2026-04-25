package main

import (
	"fmt"
	"projectshop/internal/models"
	"projectshop/internal/store"
	"strconv"
	"strings"
)

func main(){
	var s store.Storage 
	s.Items=make(map[string]models.Product)
	fmt.Println("\n=============Добро пожаловать!=============")
	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1.Добавить товар")
		fmt.Println("2.Показать склад")
		fmt.Println("3.Найти товар")
		fmt.Println("4.Купить товар")
		fmt.Println("5.Удалить товар")
		fmt.Println("0.Выход")

		var input string
		fmt.Scan(&input)
		input=strings.TrimSpace(input)
		choise, err :=strconv.Atoi(input)
		if err!=nil{
			fmt.Println("Выберите действие с помощью числа")
			continue
		}
		switch choise{
		case 1:
			var name string
			var price float64
			var amount int
			fmt.Print("Введите имя товара: ")
    		fmt.Scan(&name)
    		fmt.Print("Введите цену: ")
    		fmt.Scan(&price)
    		fmt.Print("Введите количество: ")
    		fmt.Scan(&amount)
    		product := models.Product{
    		    Name:   name,
    		    Price:  price,
    		    Amount: amount,
    		}
			err:=s.Add(product)
			if err!=nil{
				fmt.Println("ошибка при добавлении:", err)
			}else{
				fmt.Println("Товар успешно добавлен")
			}
		case 2:
			s.ShowAll()
		case 3:
			var name string
			fmt.Print("Введите имя товара для поиска:")
			fmt.Scan(&name)
			product, err:=s.Find(name)
			if err!=nil{
				fmt.Println("ошибка при поиске:", err)
			}else{
				fmt.Printf("\nНайден товар %s, цена:%.2f, кол:%d\n", product.Name, product.Price, product.Amount)
				fmt.Println("____________________________________________")
			}
		case 4:
			var name string
            var amount int
            fmt.Print("Имя товара для покупки: ")
            fmt.Scan(&name)
            fmt.Print("Сколько штук: ")
            fmt.Scan(&amount)
			err:=s.Buy(name, amount)
			if err!=nil{
				fmt.Println("ошибка при покупке:", err)
			}
		case 5:
			var name string
			fmt.Print("Какой товар хотите удалить?:")
			fmt.Scan(&name)
			err:=s.Delete(name)
			if err!=nil{
				fmt.Println("Ошибка:", err)
			}
		case 0:{
			fmt.Println("До свидания!")
			return
		}
		}
	}
}

