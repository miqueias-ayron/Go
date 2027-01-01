package users

type UserResponse struct {
	ID int
	Name string
	Email string
}

func (u User) ToUserResponse() UserResponse {
	return UserResponse{
		ID: u.ID,
		Name: u.Name,
		Email: u.Email,
	}
}