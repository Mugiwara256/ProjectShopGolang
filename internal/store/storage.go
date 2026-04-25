package store

import (
	"errors"
	"fmt"
	"projectshop/internal/models"
	"strings"
	"unicode"
)

type Storage struct{
	Items map[string]models.Product
}

func (s *Storage)Add(p models.Product)error{

	p.Name=strings.TrimSpace(p.Name)
	if p.Name==""{
		return errors.New("имя не может быть пустым")
	}
	runes:=[]rune(p.Name)
	if unicode.IsLetter(runes[0])==false{
		return errors.New("название должно начинаться с буквы")
	}
	if p.Price<=0{
		return errors.New("цена указана не коректно")
	}
	if p.Amount<=0{
		return errors.New("количество не может быть отрицательной")
	}
	existing, ok :=s.Items[p.Name]
	if ok {
		p.Amount+=existing.Amount
	}
	s.Items[p.Name]=p
	return nil
}

func (s *Storage)ShowAll(){
	if len(s.Items)==0{
		fmt.Println("На складе пока что ничего нет")
		return
	}
	fmt.Println("\n_______________Список товаров_______________")
	for _, value:=range s.Items{
		fmt.Printf("\nТовар:%s  Цена:%.2f  Количество:%d\n", value.Name, value.Price, value.Amount)
		fmt.Println("____________________________________________")
	}
}

func (s *Storage)Find(Name string)(models.Product, error){
	value, ok:=s.Items[Name]
	if ok==false{
		return models.Product{}, errors.New("товар не найден")
	}
	return value, nil
}

func (s *Storage)Buy(name string, amount int)error{
	product, err:=s.Find(name)
	if err!=nil{
		return err
	}
	if product.Amount<amount{
		return errors.New("недостаточно товара на складе")
	}
	product.Amount-=amount
	s.Items[name]=product
	totalPrice:=float64(amount)*product.Price
	fmt.Printf("Успешно купили %s, в количестве %d, цена %.2f\n", name, amount, totalPrice)
	return nil
}

func (s *Storage)Delete(name string)error{
	_, ok:=s.Items[name]
		if ok==false{
			return errors.New("невозможно удалить:такой товар не найден")
		}
		delete(s.Items, name)
		fmt.Printf("товар %s, успешно удален из склада", name)
		return nil
}