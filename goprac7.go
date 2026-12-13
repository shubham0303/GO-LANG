package main

import "fmt"

type Metadata struct {
	Manufacturer string
	CreationDate string
}

type Pricing struct {
	RetailPrice    float64
	WholesalePrice float64
	BulkPrice      float64
}

type Warehouse struct {
	WarehouseName string
	City          string
	ShelfNumber   int
	StorageZone   string
}

type Product struct {
	ProductID   int
	ProductName string
	Quantity    int
	Metadata
	Pricing
	Warehouse
}

func (p Product) Display() {
	fmt.Println("----- Product Details -----")
	fmt.Println("Product ID:", p.ProductID)
	fmt.Println("Product Name:", p.ProductName)
	fmt.Println("Quantity:", p.Quantity)

	fmt.Println("\n----- Metadata -----")
	fmt.Println("Manufacturer:", p.Manufacturer)
	fmt.Println("Creation Date:", p.CreationDate)

	fmt.Println("\n----- Pricing -----")
	fmt.Println("Retail Price: Rs.", p.RetailPrice)
	fmt.Println("Wholesale Price: Rs.", p.WholesalePrice)
	fmt.Println("Bulk Price: Rs.", p.BulkPrice)

	fmt.Println("\n----- Warehouse -----")
	fmt.Println("Warehouse:", p.WarehouseName)
	fmt.Println("City:", p.City)
	fmt.Println("Shelf Number:", p.ShelfNumber)
	fmt.Println("Storage Zone:", p.StorageZone)
}

func main() {
	product := Product{
		ProductID:   101,
		ProductName: "Laptop",
		Quantity:    20,
		Metadata: Metadata{
			Manufacturer: "HP",
			CreationDate: "21-10-2026",
		},
		Pricing: Pricing{
			RetailPrice:    55000,
			WholesalePrice: 50000,
			BulkPrice:      45000,
		},
		Warehouse: Warehouse{
			WarehouseName: "Central Warehouse",
			City:          "Pune",
			ShelfNumber:   12,
			StorageZone:   "A1",
		},
	}

	product.Display()
}
