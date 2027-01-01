package users

type UserRequest struct {
	Name string
	Email string
	Password string
}


func (u UserRequest) ToUser() User {
	return User{
		Name: u.Name,
		Email: u.Email,
	}
}