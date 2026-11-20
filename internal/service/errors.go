package service

type ValidasiError struct {
	Field string
	Pesan string
}

func (e *ValidasiError) Error() string { return e.Pesan }

type AppError struct {
	Code   string
	Pesan  string
	Status int
}

func (e *AppError) Error() string { return e.Pesan }
