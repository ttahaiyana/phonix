package converter

import (
	"github.com/ttahaiyana/phonix/model"
	"github.com/ttahaiyana/phonix/transport/dto"
)

func UserToProfile(u *model.User) *dto.Profile {
	return &dto.Profile{
		Firstname: &u.Firstname,
		Lastname:  &u.Lastname,
		Email:     &u.Email,
		Phone:     &u.Phone,
	}
}
