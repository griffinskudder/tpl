package models

type Address struct {
	Line1      string
	Line2      *string
	City       string
	State      string
	PostalCode string
	Country    string
}
