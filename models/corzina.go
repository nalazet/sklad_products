package models

type CartItem struct {
	ID        int
	UserID    UserID
	ProductID ProductID
	Quantity  int
}
