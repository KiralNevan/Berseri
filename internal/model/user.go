package model

const (
	RoleAdmin   = "admin"
	RoleNasabah = "nasabah"
)

type User struct {
	ID             int64
	Email          string
	Username       string
	Role           string
	NasabahID      *int64
	SessionVersion int
	Aktif          bool
}

func (u User) NamaTampil() string {
	if u.Role == RoleAdmin && u.Username != "" {
		return u.Username
	}
	if u.Email != "" {
		return u.Email
	}
	return u.Username
}

func (u User) LabelRole() string {
	if u.Role == RoleAdmin {
		return "Admin"
	}
	if u.Role == RoleNasabah {
		return "Nasabah"
	}
	return ""
}
