package repositories

import "Notifier/models"

type ProductFetcher interface {
	FetchProducts() ([]models.Product, error)
}

type NotificationStore interface {
	NeedsNotification(productID int64) (bool, error)
	Exists(productID int64) (bool, error)
	Insert(productID int64, title, releaseDate, price string) error
	HasChanged(productID int64, releaseDate, price string) (bool, error)
	UpdateData(productID int64, releaseDate, price string) error
	MarkNotified(productIDs []int64) error
	Close() error
}

type EmailSender interface {
	Send(to, subject, body string) error
}
