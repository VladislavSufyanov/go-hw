package hw10programoptimization

//go:generate easyjson -all $GOFILE

type User struct {
	ID       int
	Name     string
	Username string
	Email    string
	Phone    string
	Password string
	Address  string
}

func (u *User) Reset() {
	u.ID = 0
	u.Name = ""
	u.Username = ""
	u.Email = ""
	u.Phone = ""
	u.Password = ""
	u.Address = ""
}
