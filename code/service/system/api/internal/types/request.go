package types

type CommonMenuRequest struct {
	Number       uint16 `json:"number" validate:"required,min=1,max=65535"`
	Name         string `json:"name" validate:"max=64,required_if=Type 2"`
	ShortName    string `json:"short_name" validate:"max=64"`
	Addr         string `json:"addr" validate:"required_if=Type 2,max=64"`
	Path         string `json:"path" validate:"required_if=Type 2"`
	RouteName    string `json:"route_name"`
	IconType     uint8  `json:"icon_type" validate:"oneof=0 1 2"`
	Icon         string `json:"icon" validate:"required_if=IconType 1|required_if=IconType 2"`
	Type         uint8  `json:"type" validate:"required,oneof=1 2 3"`
	Show         uint8  `json:"show" validate:"required_if=Type 2,oneof=0 1 2"`
	Cache        uint8  `json:"cache" validate:"required_if=Type 2,oneof=0 1 2"`
	Status       uint8  `json:"status" validate:"required_if=Type 2,oneof=0 1 2"`
	ParentId     uint   `json:"parent_id" validate:"min=0"`
	ResourceName string `json:"resource_name" validate:"required_if=Type 3"`
	Describe     string `json:"describe" validate:"max=128"`
}

type CommonMenuRoleAuthRequest struct {
	Id     uint `json:"id"`
	MenuId uint `json:"menu_id" validate:"required,min=1"`
	RoleId uint `json:"role_id" validate:"required,min=1"`
}
