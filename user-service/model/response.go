package model

type GetAllUsersResponse struct {
	Users []User `json:"users"`
}

type CreateUserResponse struct {
	UserID uint `json:"userId"`
	UserName string `json:"username"`
}