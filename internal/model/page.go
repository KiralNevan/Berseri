package model

type FlashKind string

const (
	FlashSukses FlashKind = "success"
	FlashError  FlashKind = "error"
)

type Flash struct {
	Kind  FlashKind
	Pesan string
}

type PageData struct {
	Title  string
	Active string
	User   User
	Flash  *Flash
}
