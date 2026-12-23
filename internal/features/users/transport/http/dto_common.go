package users_transport_http

import "github.com/VadimaChernov/golang-todoapp/internal/core/domain"

type UserDTOResponse struct{
	ID          int     `json:"id"`
	Verion      int     `json:"version"`
	FullName    string  `json:"full_name"`
	PhoneNumber *string `json:"phone_number"`
}

func UserDTOFromDomain(user domain.User)UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Verion:      user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func UsersDTOFromDomains(users []domain.User)[]UserDTOResponse{
	usersDTO := make([]UserDTOResponse, len(users))
	for i, user := range users{
		usersDTO[i] = UserDTOFromDomain(user)
	}
	return usersDTO
}