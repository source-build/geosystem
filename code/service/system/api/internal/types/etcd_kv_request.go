package types

type EtcdKVListRequest struct {
	Prefix            string `json:"prefix" validate:"required,max=1024"`
	LastKey           string `json:"last_key" validate:"max=1024"`
	Limit             int64  `json:"limit" validate:"required,min=1,max=100"`
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}

type EtcdKVDetailRequest struct {
	Key               string `json:"key" validate:"required,max=1024"`
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}

type CreateEtcdKVRequest struct {
	Key               string `json:"key" validate:"required,max=1024"`
	Value             string `json:"value" validate:"max=1048576"`
	LeaseID           int64  `json:"lease_id"`
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}

type UpdateEtcdKVRequest struct {
	Key               string `json:"key" validate:"required,max=1024"`
	Value             string `json:"value" validate:"max=1048576"`
	ModRevision       int64  `json:"mod_revision" validate:"required,min=1"`
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}

type EtcdStatusRequest struct {
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}

type DeleteEtcdKVRequest struct {
	Key               string `json:"key" validate:"required,max=1024"`
	ModRevision       int64  `json:"mod_revision" validate:"required,min=1"`
	SecondaryPassword string `json:"secondary_password" validate:"required,max=256"`
}
