package main

import (
	"fmt"
	"os"
)



type Page struct{
	Title string
	Body []byte
}

func (p* Page)save() error{
	fileName := p.Title + ".txt"
	return os.WriteFile(fileName, p.Body, 0600) //the perms are in octal,
}

func loadPage(Title string) (*Page,error){
	fileName := Title + ".txt"
	body, err := os.ReadFile(fileName)

	if err != nil {
		return nil, err
	}
	
	return &Page{Title:fileName , Body: body}, nil
}


func main(){
	p1 := &Page{Title: "trial",Body: []byte("TEMP DATA. Let's see what happenes")}
	p1.save()

	p2,_ := loadPage(p1.Title)

	fmt.Println(string(p2.Body))

}
