package migrations

import "github.com/go-gormigrate/gormigrate/v2"

var AllMigrations = []*gormigrate.Migration{
	&M20251127018CreateAdress,
	&M20251127018CreateCartItem,
	&M20251127018CreateOrder,
	&M20251127018CreateOrderItem,
	&M20251127018CreateProduct,
	&M20251127018Favorite,
	&M20251127018CreateUser,
}
