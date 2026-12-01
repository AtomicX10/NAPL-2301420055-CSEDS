package main
import "fmt"

type Book struct{
	Title string
	Price float64
	Copies int
}

func (b Book) TotalValue() float64 {
	return b.Price * float64(b.Copies)
}

func (b*Book) ApplyDiscount(percent float64){
	b.Price = b.Price - (b.Price * percent / 100)
}

func main() {
	book1 := Book{
		Title:  "Narnia",
		Price:  500.00,
		Copies: 3,
	}

	book2 := Book{
		Title:  "Harry Potter",
		Price:  800.00,
		Copies: 2,
	}

	fmt.Printf("%s Total Value: %.2f\n", book1.Title, book1.TotalValue())
	fmt.Printf("%s Total Value: %.2f\n", book2.Title, book2.TotalValue())

	book1.ApplyDiscount(10)

	fmt.Printf("\nAfter 10%% discount on %s:\n", book1.Title)
	fmt.Printf("New Price: %.2f\n", book1.Price)
	fmt.Printf("New Total Value: %.2f\n", book1.TotalValue())
}
//Pointer reciever is needed because this method modifies the original Book.